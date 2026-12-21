# MiniMax H3 自部署视频 API

该插件适配 MidCloud 的 MiniMax-H3 自部署异步视频接口，使用统一视频任务输入并通过声明式协议完成创建、轮询和视频下载。

支持的模型是 `minimax-h3-std` 和 `minimax-h3-turbo`。创建接口使用 `POST /minimax/self1/v1/media/generations`，查询接口使用 `GET /minimax/self1/v1/media/tasks/{task_id}`。

插件支持文生视频、首帧、尾帧、首尾帧和多模态参考。参考图片、视频和音频必须是上游可访问的公网 HTTPS 地址。首尾帧不能与参考素材混用，尾帧必须同时提供首帧。

完整字段说明见 [docs/interface.md](docs/interface.md)。
