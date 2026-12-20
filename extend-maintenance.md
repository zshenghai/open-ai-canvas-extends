# 影策 Fork 维护约定

`origin/midcloud` 是 Fork 唯一长期分支。官方代码只从 `upstream` 获取。开始前核对[交接记录](extend-handover.md)中的远端和最近一次已纳入的官方提交。

GitHub 默认分支也应设为 `midcloud`。首次建线从核实过的 `origin/main` 起步，以它执行首次验证。推送 `midcloud` 后由管理员切换默认分支。确认远端 HEAD 已指向 `midcloud`，且 `git merge-base --is-ancestor origin/main origin/midcloud` 成功，再查开放 PR、分支保护、部署依赖及工作树。仅在获准且没有独有工作时清理旧 `main`。过渡期间不向 `main` 双写，不清理 `upstream/main`。

**发布边界**　当前 [发布工作流](.github/workflows/publish-images.yml) 监听 `main` 和 `v*` 标签推送，即使只改文档也可能[更新镜像](.github/scripts/promote-image.sh)。[质量检查](.github/workflows/quality.yml) 由 PR 或其他工作流调用。直接推 `midcloud` 不触发这两条流程。每次升级都要重新核对触发条件。合入源码不包括推送官方标签、改写发行元数据或部署服务器。官方镜像不包含本地扩展，启用[在线更新](docs/content/docs/backend/system-update.mdx)前须另核对产物来源、备份与回退。

## 开始开发

下列命令在仓库根目录逐条执行。工作区有改动、合并或变基未结束、命令异常时先停下排查。保留未推送提交和其他工作树。临时分支从最新远端创建，功能用 `feat/`，修复用 `fix/`，维护用 `chore/` 或 `docs/`，升级用 `upgrade/`。

```bash
git status -sb
git fetch --no-tags origin
git switch -c feat/canvas-example --no-track origin/midcloud
```

替换示例分支名。只需升级时跳过建功能分支的命令，按下节操作。普通功能和版本升级分开提交。未发布的功能分支在验证前按 AGENTS.md 第 8 节变基到最新 `origin/midcloud`。升级分支必须保留官方祖先关系，主线前进时从新起点重新合并，避免普通 rebase 展平升级历史。

## 合入官方版本

1. 查看[官方发行说明](https://github.com/ddcat-ai/open-ai-canvas/releases)和 [CHANGELOG](CHANGELOG.md)，选定完整标签。用最近一次记录的官方提交作为 `base`，首次为 `1d30d601`。下面用已包含的标签演示核对，实际升级先替换 `tag`。

```bash
base=1d30d601
tag=v1.9.2
git fetch --no-tags origin
git ls-remote upstream "refs/tags/$tag" "refs/tags/$tag^{}"
git fetch --no-tags upstream tag "$tag"
target=$(git rev-parse "refs/tags/$tag^{commit}")
git merge-base --is-ancestor "$base" origin/midcloud
git merge-base --is-ancestor "$target" origin/midcloud
```

核对远端提交与 `target`，附注标签看 `^{}` 那行。标签不符、被移动或旧基线丢失时停止。最后一条返回 0 表示已包含，**到此结束**。只有返回 1 才继续，其他状态为错误。若目标不包含旧基线，先查是否为并行维护线或历史重写，明确取舍后再操作。

2. 分别盘点 Fork、上游和冲突。预演不会改工作树或暂存区。退出码 0 表示可自动合并，1 表示有冲突，其他错误先排查。

```bash
git merge-base --is-ancestor "$base" "$target"
git diff --name-status "$base" origin/midcloud
git diff --name-status "$base" "$target"
git merge-tree --write-tree --name-only origin/midcloud "$target"
```

3. 获授权实际升级时才创建分支。保留合并提交，不用 squash、拷贝文件或只改 VERSION 来标记升级。

```bash
git switch -c "upgrade/$tag" --no-track origin/midcloud
git merge --no-ff --no-commit "$target"
git diff --name-only --diff-filter=U
```

对照共同祖先、当前扩展和官方改动逐块处理，保留上游安全修复及本地行为。逐个暂存解决的文件，复查自动合并的接口、迁移、锁文件、工作流和 AGENTS.md 入口。更新交接记录。放弃未提交的本次合并可用 `git merge --abort`。确认无未解决文件且合并仍在进行后执行以下命令。

```bash
git diff --cached --check
git commit -m "chore(upstream): 影策 - 合入官方 $tag"
git merge-base --is-ancestor "$target" HEAD
git diff --name-status "$target" HEAD
```

逐项对照原 Fork 差异，解释新增、消失或已由上游接管的行为。提交进入历史不保证功能仍有效。

## 扩展怎么接入

先找已有配置、插件或业务入口。能独立实现的代码和测试放在对应模块，文档及前端独立文件优先用 `extend-`，Go 按现有命名用 `extend_*.go`、`extend_*_test.go`。保留框架约定的清单名、导出和后缀。确需修改官方文件时，只改必要的调用、注册、类型声明和校验，记录原因。不要复制整份上游实现、构建时打补丁或为避开一行修改另建框架。保留 [LICENSE](LICENSE)、[NOTICE](NOTICE) 和上游署名。

| 要改什么 | 先看哪里 | 合并后重点复验 |
| --- | --- | --- |
| 渠道、模型协议或画布插件 | [插件契约](docs/content/docs/plugins/plugin-system.mdx)、[已有协议包](plugin-packages/atlascloud-image/manifest.json)、[后端适配](backend/internal/protocol/adapter.go) | 核对插件 ID、版本、权限和宿主支持范围。检查禁用、超时、失败和重试，防止重复提交任务或扣费 |
| 画布、项目和素材 | `components/canvas/`、`stores/canvas/` 和 `lib/canvas/`（均在 `web/src/` 下），[领域术语](CONTEXT.md) | 旧项目打开、编辑、保存再加载。区分产出模型与选用模型，检查切换账号后的缓存隔离及素材引用 |
| 业务 API 和任务 | [前端 http](web/src/services/api/request.ts)、[代码地图](docs/content/docs/backend/code-map.mdx)、[接口约定](docs/content/docs/backend/http-api.mdx) | 后端按 handler → service 别名 → app/领域包 → repository 分层。检查越权、失败响应、在途任务和事件续传 |
| Agent | `backend/agent-runtime/pi/`、`yingce-agent/` | 分别核对内嵌与远程路径。远程失败不能回退内嵌重复执行 |
| 持久化 | [模型清单](backend/internal/database/schema.go)、[迁移序列](backend/internal/database/migrations.go)、[数据库文档](docs/content/docs/backend/backend-database.mdx) | 检查两侧新增的版本号、名称、checksum 与 `CurrentSchemaVersion`。在隔离 SQLite 和 PostgreSQL 验证新建、旧库升级、再次启动和数据保留 |

迁移编号冲突时先查哪些版本已经落库。仅在所有目标环境都未应用时才可重排本地新迁移。已应用的历史不能改号、改校验值或删账本强行通过。先制定可验证的衔接与恢复方案，再合入。参考[历史迁移测试](backend/internal/database/migrations_lineage_test.go)。

### 每项扩展留下什么

在[交接记录](extend-handover.md)按功能维护一条记录，写清需求与验收条件、独立文件、改动的官方文件及原因、开关或撤回方式、数据影响、回归命令与结果、待验项。复杂功能再拆独立专题。涉及产品行为时按 AGENTS.md 第 9 节同步对应专题和[待验收清单](docs/content/docs/progress/pending-test.mdx)。上游已有同等实现时，先比较权限、历史数据和行为，再决定是否移除重复代码并保留回归覆盖。

## 验证与推送

在干净的隔离工作树验证最终提交，按 [AGENTS.md](AGENTS.md) 第 8 节和[贡献指南](CONTRIBUTING.md)执行。脚本默认比较 `origin/main`，日常必须显式指定 `--base origin/midcloud`，保留其余默认检查范围。

```bash
git fetch --no-tags origin
git status -sb
git merge-base --is-ancestor origin/midcloud HEAD
git diff --check origin/midcloud HEAD
bun scripts/verify-before-push.mjs --base origin/midcloud
```

脚本按路径选检查。纯文档另查链接、示例命令和基线。升级时补前后端构建（分别在 `web/` 执行 `bun run build`、`backend/` 执行 `go build ./...`）、受影响功能回归及数据检查。插件、独立 Agent、文档站和部署改动另按实际范围验证。记录脚本总结、跳过项和未覆盖的支付插件双架构、PostgreSQL、Redis 等检查。直接推送主线没有自动 CI 兜底，不能将跳过写成通过。

用户已授权推送主线、验证通过且提交范围无误时，从已验证分支推送确切提交。遇到并发更新导致拒推，重新同步并验证，禁止强推。

```bash
tested=$(git rev-parse HEAD)
git push --no-follow-tags origin "${tested}:refs/heads/midcloud"
git fetch --no-tags origin
git merge-base --is-ancestor "$tested" origin/midcloud
git ls-remote --symref origin HEAD refs/heads/midcloud
```

在干净的本地 `midcloud` 上用 `git merge --ff-only origin/midcloud` 同步。若触发工作流，按提交号核对 [Actions](https://github.com/zshenghai/open-ai-canvas-extends/actions) 中的质量检查及镜像发布结果，未运行或无权查看时明确记录。确认远端已包含本次提交后，再检查工作树、开放 PR 和其他协作者的提交。仅在获准时清理本次已合入的临时分支。失败或待验的工作保留分支和阻塞记录。
