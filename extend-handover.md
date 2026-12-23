# 影策 Fork 交接

日常开发从 `origin/midcloud` 开始。先读 [AGENTS.md](AGENTS.md) 和 [Fork 维护约定](extend-maintenance.md)。涉及画布文案时再读 [CONTEXT.md](CONTEXT.md)。

## 官方基线

| 2026-12-20 首次核对 | 结果 |
| --- | --- |
| Fork | [zshenghai/open-ai-canvas-extends](https://github.com/zshenghai/open-ai-canvas-extends)，`midcloud` 是唯一长期分支和 GitHub 默认分支 |
| 官方源 | [ddcat-ai/open-ai-canvas](https://github.com/ddcat-ai/open-ai-canvas)，远端名 `upstream` |
| 已包含的官方标签 | [v1.9.2](https://github.com/ddcat-ai/open-ai-canvas/releases/tag/v1.9.2)，解引用后为 `ff1211f762c9922e5b7ea89e7da69243be1e4c11` |
| **已纳入的官方提交** | `1d30d601eecaa2645fd9bdd430836d72417353e6`，建档时 Fork 与官方的 `main` 完全相同 |

[VERSION](VERSION) 仍为 `v1.9.2`，实际起点已多出 28 个官方提交，包含数据库迁移 122–126。盘点扩展从上表的**官方提交**开始。直接与标签比较会把 369 个文件的官方变动算进来。即使以后两端的主线 都发生变化，也能通过提交号复核这次起点。

## 新电脑接手

先配置个人 GitHub 访问权限。以下命令用于全新克隆，显式选择 `midcloud`。已有仓库先看 `git status -sb`、`git branch -vv` 和 `git remote -v`，跳过克隆和已有的远端配置。若地址不匹配，先查原因。远端别名和本机抓取的官方标签不会随分支推送。

```bash
git clone --branch midcloud git@github.com:zshenghai/open-ai-canvas-extends.git
cd open-ai-canvas-extends
git remote add upstream https://github.com/ddcat-ai/open-ai-canvas.git
git fetch --no-tags upstream main tag v1.9.2
git rev-parse 'v1.9.2^{commit}'
git merge-base --is-ancestor v1.9.2 1d30d601
git rev-list --count v1.9.2..1d30d601
git merge-base --is-ancestor 1d30d601 HEAD
git status -sb
```

两次祖先检查应返回 0，计数应为 28。后续如有升级，按下方最近一次升级记录抓取对应标签并检查其提交已包含在主线。依赖与测试环境见 [贡献指南](CONTRIBUTING.md) 和 [CI 配置](.github/workflows/quality.yml)。当前后端版本要求见 [go.mod](backend/go.mod)，前端使用 Bun。纯维护文档无需安装业务依赖或启动服务。

旧电脑先执行 `git fetch --no-tags origin` 和 `git branch -vv`，没有本地主线时在干净工作区执行 `git switch --track origin/midcloud`。用 `git ls-remote --symref origin HEAD` 核对 GitHub 默认分支，确认已是 `midcloud` 后执行 `git remote set-head origin -a` 更新本机指向。旧 `main` 的处理见[分支约定](extend-maintenance.md)。

本地调试数据用 `.local/project-workbench-debug`，临时文件用 `.local/tmp/`。不要提交真实画布、上传素材、数据库、密钥、连接串或部署环境。测试用合成数据和独立服务。

## 扩展与升级记录

- **建档**：仅在官方 `AGENTS.md` 增加维护入口，便于新会话找到这两份记录。其余改动是独立的 `extend-*.md`。尚无 Fork 业务扩展、独有迁移或部署记录。撤回文档不涉及数据变更。
- **2026-12-20 验证**：GitHub 将原 `main` 直接改名为 `midcloud`。推送 `b16de715` 后核对远端只剩该分支，HEAD 指向它。官方最新 Release 为 `v1.9.2`，祖先检查通过，合并预演没有文件变更。已核验文档链接和 Bash、zsh 语法。推送前脚本识别 3 份文档，返回“没有需要运行的检查”。未运行应用构建或业务测试。
- **MidCloud Studio 单机部署**　[部署与初始化](deploy/midcloud-studio/README.md)合并模型接入、计费、存储和集群分析。[独立编排](extend-compose.studio.yml)使用外部数据库和 Redis，未修改官方文件。已核验迁移、容器健康、HTTPS、首页脚本和公开设置接口。模型、素材与计费仍需带登录状态验收。回退前保留持久化数据并确认数据库版本兼容。
- **2026-12-21 MiniMax H3 自部署视频协议**　新增 `plugin-packages/minimax-h3-self-hosted/` 及 `minimax-h3-self-hosted.yingce-plugin`，适配 MidCloud 的 `/minimax/self1/v1/media/generations` 创建接口和 `/minimax/self1/v1/media/tasks/{task_id}` 查询接口。仅新增独立声明式插件与文档，没有修改官方业务文件。已完成 JSON 解析、插件打包、包目录发现和空白字符检查。尚未使用真实 Token 提交视频任务，后端完整测试和线上轮询、下载、计费链路待验收。
- **2026-12-22 素材签名地址**　`backend/internal/app/resource_access.go` 为平台签名地址添加带后缀的文件名。`resource_generated.go` 在没有原始后缀且 MIME 为 `video/mp4` 时固定使用 `.mp4`，避免 Windows 选中 `.m4v`。`resource_test.go` 使用预置测试密钥。Windows Go 1.25.14 下，签名地址、媒体后缀和对象键回归测试均通过。尚未覆盖 Windows 首次创建密钥时的目录同步问题，MiniMax H3 真实取图仍待验证。
- **2026-12-22 火山方舟 Seedream 5.5 图片尺寸**　先选协议再填 `doubao-seedream-5-5-261028` 时，表单曾保留通用尺寸且缺少换算表。`web/src/lib/protocol-image-presets.ts` 和 `image-parameters.ts` 复用型号专属表。`channel-model-editor-form.ts`、`model-capability-editor.tsx` 和 `image-parameter-fields.tsx` 将模型名传到初始化、增档和画幅编辑逻辑。`backend/internal/app/model_capability.go` 只为该型号的 `volcengine-ark-image` 像素参数空表补值，按启用范围裁剪，保留手填预设。无需迁移或批量写库，撤回上述修改即可停止自动补表，已保存的预设保留。
  - 隔离环境执行 `bun test test/extend-seedream55-presets.test.ts` 和 `go test ./internal/app -run '^TestSeedream55'`，连同周边回归共通过前端 135 项、后端 33 项。`bun run typecheck`、Prettier 和 gofmt 检查通过。用表单导出的配置及其空表版本分别构造插件请求，各 24 组像素值全部匹配。真实画布和上游出图待[手工验收](docs/content/docs/progress/pending-test.mdx)。
- **2026-12-22 MidCloud 中转 Seedance 2.0**　新增 `plugin-packages/midcloud-seedance-20/` 及同名安装包。创建和查询使用 `/doubao/api/v3/contents/generations/tasks`，查询只用 MidCloud 返回的 `id`。在前后端共用的 `backend/internal/app/video_model_presets.json` 注册标准版和 Fast/Mini 两组预设，使渠道表单与服务端校验按型号匹配。保留原有直连和 2.5 协议。`.gitignore` 放行[配置专题](docs/content/docs/backend/extend-midcloud-seedance-20.mdx)，文档索引、侧栏和待验清单已同步。无需迁移数据库。撤回时等在途任务完成，切回原线路及能力设置，再停用插件并移除两组预设。
  - 隔离环境执行 `go test ./internal/protocol -count=1` 及 `go test ./internal/app -run '^TestMidCloudSeedance'` 对应测试和周边回归，协议包和 12 项应用测试通过。已核对单图、图加视频的参考角色，模拟服务验证单图首帧只创建一次、轮询两次并下载一次。前端 `bun test test/extend-midcloud-seedance.test.ts test/model-capabilities.test.ts test/channel-model-editor-form.test.ts test/request-protocol-form.test.ts` 通过 58 项，`bun run typecheck` 通过。真实令牌的分组授权、素材读取、生成和计费待[手工验收](docs/content/docs/progress/pending-test.mdx)。
- **2026-12-23 中云默认品牌**　前端 `web/src/lib/extend-brand.ts` 与后端 `backend/internal/kernel/extend_brand.go` 定义默认站名。为统一首次加载、登录、欢迎、画布、邮件及恢复默认时的显示，调整 `web/index.html`、外观状态、页面和多语言文案，以及后端 `appearance*.go`、`site_index.go`、`auth` 和内置工作流。登录页默认英文为 `MIDCLOUD STUDIO`。保留作者署名、外部服务名、技能 ID 和协议标识。
  - `backend/internal/app/extend_brand.go` 读取完整匹配的旧默认值时转换站名、助手名、SEO 和页脚，保留年份和自定义文案。读取外观不写库，无需数据库迁移。旧默认邮件发件人跟随站名。`skills_builtin.go` 保存升级后的技能包前重新读取已同步的记录，防止旧名称覆盖新名称。沿用启动同步与版本历史，保留管理员自定义信息。回退时撤回本次代码并重新构建，已保存的自定义设置可在后台调整。
  - 隔离环境运行 `bun test` 相关 13 个文件共 60 项，`bun run typecheck` 与 `bun run build` 均通过。使用本地构建产物和模拟访客接口，在 Chrome 核对登录页与欢迎页的标题、正文，以及登录页英文标识、协议和页脚。线上展示、画布与邮件见[手工验收](docs/content/docs/progress/pending-test.mdx)。
  - `go test -count=1 ./internal/skills` 通过 71 项，与 `internal/app`、`internal/auth`、`internal/handler` 和技能专项测试合计通过 134 项（去重）。Windows 下 `TestAppearanceUpdateAnnouncementMediaRangeAndDisabledAccess` 返回 HTTP 500，在修改前也能复现，已从重跑中排除。
- **2026-12-23 调用协议与插件品牌**　协议目录使用插件清单的作者作为厂商，旧版插件会把旧品牌带回选择框。`web/src/lib/extend-brand.ts` 与 `services/api/plugin-catalog.ts` 统一后台和个人渠道的厂商、搜索与选中来源。同步调整插件中心、后台插件管理、请求协议只读说明、服务商向导及 `scripts/provider-catalog/` 中的平台文案。渠道请求头编辑器的 User-Agent 预填值与后端 `CanvasViewport/1.0` 对齐。
  - 保留原始清单、安装包、外部服务名、协议标识与用户配置。无需迁移或重装插件。回退时撤回上述前端和目录修改并重新构建，已保存的自定义请求头继续生效。
  - 隔离环境核对 134 份清单，121 份转换品牌，13 份保留原厂商，文档中的清单原文均一致。10 个测试文件共 79 项通过，另用真实选择组件和模拟目录验证搜索、切换与清空搜索。前端生产构建含类型检查通过。线上登录后展示见[手工验收](docs/content/docs/progress/pending-test.mdx)。
- **下次升级**：追加日期、旧基线、官方标签和解引用后的提交号、冲突取舍、保留或退场的接入点、验证结果和遗留风险。合入后用 `git log --first-parent --merges --oneline origin/midcloud` 查合并提交。保留首次核对记录。
