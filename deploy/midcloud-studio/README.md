# MidCloud Studio 部署与初始化

本文面向维护 `midcloud` 分支的部署人员。采用单机源码构建、外部 PostgreSQL 和 Redis、应用本地持久化存储，HTTPS 由独立网关终止。模型统一接入 New API，Studio 独立管理用户、充值和积分。仅部署应用时无需 GPU。

## 1. 准备环境

使用 Linux、Git、Docker Engine、Compose V2 和支持 `--resource` 的 Buildx。使用仓库根目录的[独立编排](../../extend-compose.studio.yml)，只启动 Web、后端和 Agent，迁移服务一次性运行。该方式自行构建与更新镜像，不使用官方 Host Updater。

- 在登录用户的私有目录内检出指定提交。以下命令假设源码位于 `~/midcloud-studio/source`，都从源码根目录执行。构建上下文内的源码应允许镜像内的非 root 用户读取，保留脚本执行权限。不要将凭据放入源码目录。
- 为应用准备空的 PostgreSQL 专用库和专用角色，授予该库内迁移、建表和读写权限。迁移与后端使用同一个可写入口。不要给应用超级用户权限。
- 为 Studio 分配 Redis 库，确认没有其他应用使用。空库只表示当时未见数据。逻辑库共享内存和 Pub/Sub 频道，需要额外的权限隔离。当前[协调器](../../backend/internal/platform/coordination.go)使用直连 URL，主库切换需要稳定写入口或调整连接并重建后端。
- 准备受限的内网监听地址，允许受信网关访问 Web 的 13000 端口。数据库、Redis、后端和 Agent 无需额外发布端口。

### 运行配置

在源码目录外创建 `../studio.env`，仅允许登录用户读写，权限为 `0600`。通过受保护的编辑器填写以下变量。不要提交实际配置，也不要打印完整的 Compose 展开结果。

| 变量 | 填写要求 |
| --- | --- |
| `STUDIO_VERSION` | 与三个镜像标签一致，使用下文生成的提交短号 |
| `STUDIO_BIND_IP` | 供网关访问的主机内网 IP |
| `STUDIO_ORIGIN` | 浏览器实际访问的来源，例如 `https://studio.example.com`，不带路径和末尾斜杠，同时用于公开地址与 CORS |
| `DATABASE_URL` | PostgreSQL 专用连接，包含角色、密码、写入口、库名和适用的 TLS 设置 |
| `REDIS_URL` | Redis 可写入口的认证连接，指定已分配的逻辑库 |
| `YINGCE_AGENT_TOKEN` | 独立的高强度随机密钥，后端和 Agent 共享 |

连接字符串里的用户名和密码按 URL 规则编码。测试期先在受控网络完成首次注册，再开放网关。

## 2. 从源码构建

三个镜像使用同一个提交。以下记录演示部署使用的 Linux Bash 构建方式，先检查工作区和选定版本，再逐条执行。构建过程中遇到 Bun 在 Vite 转换完成后长时间没有进展，因此用 Node 运行同一 Vite 入口。保留原依赖锁文件，通过标准输入传递临时构建定义。后端示例使用可访问的模块和系统软件镜像源，并确保插件文件对运行用户可读。上游 Dockerfile 变更后需复核文本替换是否仍匹配。

```bash
cd ~/midcloud-studio/source
set -euo pipefail
version=$(git rev-parse --short=8 HEAD)
docker buildx build --resource cpu-quota=100000 --resource memory=1g --load \
  -f yingce-agent/Dockerfile -t "midcloud-studio-yingce-agent:$version" .
sed -e '/^RUN CANVAS_PACKAGED/i COPY --from=node:22.19-bookworm-slim /usr/local/bin/node /usr/local/bin/node' \
    -e 's/CANVAS_PACKAGED_INSPIRATIONS=1 bun --bun/CANVAS_PACKAGED_INSPIRATIONS=1 node --max-old-space-size=3584/' Dockerfile |
  docker buildx build --resource cpu-quota=150000 --resource memory=5g --load \
    --build-arg BUILD_COMMIT="$version" -f - -t "midcloud-studio-web:$version" .
sed -e 's@^RUN apk add@RUN sed -i "s|dl-cdn.alpinelinux.org|mirrors.aliyun.com|g" /etc/apk/repositories \&\& apk add@' \
    -e '/^COPY --from=payment-package-smoke /a RUN chmod 0644 /app/plugin-packages/*.yingce-plugin' backend/Dockerfile |
  docker buildx build --resource cpu-quota=180000 --resource memory=4g --load \
    --build-arg GOPROXY=https://goproxy.cn --build-arg BUILD_COMMIT="$version" \
    -f - -t "midcloud-studio-backend:$version" .
```

## 3. 挂载目录与启动

在专用数据目录 `/data/midcloud-studio` 下创建以下子目录。先检查挂载点和目录是否已有数据。只配置本应用新目录的权限，避免递归修改已有数据。

| 子目录 | 用途和权限 |
| --- | --- |
| `backend` | 后端数据、素材和按需生成的 `.settings-key`，后端 app 用户可写 |
| `web` | 前端发布文件，Web 可写，后端可读 |
| `logs/backend`、`logs/migrate` | 后端和迁移进程可写 |
| `logs/agent`、`logs/web` | 分别允许 Agent 和 Web 进程写入 |

可用以下命令确定镜像使用的 UID 和 GID。运行日志写入上述文件目录，Compose 已关闭 Docker 日志驱动，长期使用前应配置文件轮转。

```bash
docker run --rm --network none --entrypoint id "midcloud-studio-backend:$version"
docker run --rm --network none --entrypoint id "midcloud-studio-yingce-agent:$version"
```

首次启动前复核数据库目标。后端等待迁移成功及 Agent 健康，Web 等待后端就绪。迁移退出码应为 0，另外三个服务应显示 healthy。迁移失败时先排查专用库权限和迁移日志。

```bash
cd ~/midcloud-studio/source
docker compose --env-file ../studio.env -f extend-compose.studio.yml config --quiet
docker compose --env-file ../studio.env -f extend-compose.studio.yml up -d --pull never --wait --wait-timeout 600
docker compose --env-file ../studio.env -f extend-compose.studio.yml ps -a
```

## 4. 首次注册、HTTPS 和验收

1. 在受控入口创建首位管理员。空库允许首次注册，即使公开注册开关已关闭。完成后确认 `/api/auth/settings` 的 `data.firstUser` 为 false，并核对 `data.registrationEnabled` 符合开放策略。已有管理员时跳过注册。
2. 网关保留原始 Host，正确传递 HTTPS 协议头，限制可信代理来源。核对上传大小、视频 Range 和指定事件流路径的超时与缓冲，参考[内部代理配置](../../nginx.conf)。
3. 如果从临时入口切换到 HTTPS，更新 `../studio.env` 中的 `STUDIO_ORIGIN`。确认无在途任务后，仅重新创建后端，待就绪再刷新 Web 的上游解析。此操作可能短暂中断访问。

```bash
studio_compose() {
  docker compose --env-file ../studio.env -f extend-compose.studio.yml "$@"
}
studio_compose config --quiet &&
  studio_compose up -d --no-deps --pull never --wait --wait-timeout 180 backend &&
  studio_compose exec -T web nginx -t &&
  studio_compose exec -T web nginx -s reload
```

4. 从外部验证 HTTP 跳转、TLS 证书链与域名、首页及脚本、`/api/health/ready`、`/api/auth/settings` 和 `/api/public/appearance`。后两个接口同时检查业务码为 0。用真实浏览器验证登录、素材上传和重新打开画布。不要将健康检查视为模型验收。
5. 在「站点及外观」配置品牌，再按下节配置模型。正式开放前检查存储额度、限流、模型价格和用户权限。按需配置发信、验证码和支付。

## 5. 模型能力与中转协议

后端定义了[四类模型能力](../../backend/internal/protocol/types.go)。以下是仓库中已有的协议及代表性模型系列，实际开放型号和参数以中转站配置及调用结果为准。

| 类型 | 典型场景与模型系列 | 可选协议 |
| --- | --- | --- |
| 文本 | 剧本、分镜、视觉理解、Agent 工具调用。GPT、Claude、Gemini、DeepSeek、Qwen | [New API Chat](../../plugin-packages/newapi-chat/manifest.json) 使用 `/v1/chat/completions`，另有 [Responses](../../plugin-packages/openai-responses/manifest.json) 和 Claude Messages |
| 图片 | 角色、场景、分镜、参考图编辑。GPT Image、Gemini、Seedream、FLUX | [OpenAI Images](../../plugin-packages/openai-images/manifest.json) 使用 `/v1/images/generations` 和 `/v1/images/edits` |
| 视频 | 文生视频、图生视频、多素材参考。Sora、Veo、Seedance、可灵、Wan | 支持多种异步协议，见下表 |
| 音频 | 角色配音、文字转语音。OpenAI TTS、豆包语音 | [OpenAI Audio](../../plugin-packages/openai-audio/manifest.json) 使用 `/v1/audio/speech`，另有异步音频插件 |

Agent、短剧和电商设计会组合调用多类模型。多模态输入、工具调用、流式输出都要按型号验证。模型推理由外部 API 承担时，应用主机无需部署模型权重或 GPU。视频转码和合成仍消耗本机 CPU、磁盘和内存。

### 视频协议选择

| 插件 | 创建任务 | 输入区别 |
| --- | --- | --- |
| [OpenAI Videos](../../plugin-packages/openai-videos/manifest.json) | `POST /v1/videos` | multipart 表单，参考图使用 `input_reference` |
| [NewAPI Media Task](../../plugin-packages/newapi-media-task-v1/manifest.json) | `POST /v1/videos` | JSON，参考素材放在 `input.media[]` |
| [NewAPI Video Generations](../../plugin-packages/newapi-video-generations-v1/manifest.json) | `POST /v1/video/generations` | JSON，按图片、视频、音频分别传 URL 数组 |

同一路径可能接受不同请求体。先核对中转站版本、上游渠道和示例请求，再测试创建、按任务 ID 查询、失败状态、结果下载及保存。使用 URL 传递参考素材时，要验证上游在任务执行期间能够访问受控链接，避免公开整个素材目录。

### 接入步骤

1. 在后台「渠道与模型」添加 New API 网站，设置 Base URL 和模型目录格式，配置专用限额 Key 分组。仅通过受保护的后台录入凭据。
2. 读取模型目录，逐个核对模型 ID、类型、插件协议和版本。目录读取成功只证明型号可见。
3. 配置分辨率、时长、参考素材限制、成本、积分售价及用户可用状态。先用少量代表型号完成验证，再批量开放。
4. 协议不匹配时优先检查[现有插件](../../plugin-packages/)和[渠道配置说明](../../docs/content/docs/backend/channel-configuration.mdx)，再评估是否需要新增适配。

## 6. 账户、计费与品牌

Studio 现有流程覆盖[任务报价](../../backend/internal/app/task_creation.go)、[积分预留](../../backend/internal/repository/finance.go)、[结算和退款](../../backend/internal/repository/finance_billing.go)。演示期建议关闭公开注册和真实支付，使用受控账号及限额积分验证成功扣费、失败退款和重试。商业上线前再验收充值到账、订单对账及异常处理。

未来若重启账户整合，统一登录和共享余额应分开评估。Studio 已有 [OIDC 客户端](../../backend/internal/auth/oidc.go)，仍需确认双方能否接入同一身份源及如何绑定存量账号。共享余额难度较高，需要确定唯一扣款方，处理异步预扣、超时、重复回调、退款、对账和存量积分。当前不改动 New API 用户表或余额。

品牌优先使用后台[站点及外观配置](../../backend/internal/app/appearance.go)，设置 MidCloud Studio 名称、明暗 Logo、登录页文案和 SEO 标题。另行核对浏览器图标、邮件、分享页和固定文案。保留 [LICENSE](../../LICENSE)、[NOTICE](../../NOTICE) 及第三方声明。

## 7. 素材、扩展和升级

- [上传服务](../../backend/internal/app/resource_store.go)在数据库记录用户、资源 ID、类型、对象路径、大小、媒体参数和状态。文件正文写入后端持久化目录，画布和素材库通过资源记录引用。浏览器缓存不能代替服务端备份。
- 本地容器路径为 `/data/resources/users/<用户ID>/<类型>/<年>/<月>/<日>/<唯一ID>.<扩展名>`，见[路径生成逻辑](../../backend/internal/app/resource_generated.go)。建议将宿主机专属目录挂载至后端 `/data`，避免重建容器后丢失文件。
- 访问资源时通过平台权限校验。清理前检查素材引用，避免直接按日期删除文件。后续可选[平台或用户对象存储](../../backend/internal/app/resource_oss.go)，包括阿里云 OSS、腾讯云 COS、七牛 Kodo、火山引擎 TOS 和 S3 兼容服务。
- 生产使用前备份专用数据库、后端数据、密钥及部署配置并演练恢复。视频容量可按“单个文件平均大小 × 每日新增数量 × 保留天数”估算，还需留出上传、转码和备份空间。
- 单机可利用 PostgreSQL 任务锁与 Redis 协调。多机扩展前需要共享素材和暂存文件、保持加密密钥一致、确保 Agent 回调能定位发起请求的后端，并验证任务租约、故障恢复和扣费幂等。
- 更新时记录原版本、确认迁移兼容性，构建新版本后再更新镜像标签。迁移后回退前应先确认旧代码能使用新结构。仅回退镜像无法恢复数据库和文件。
