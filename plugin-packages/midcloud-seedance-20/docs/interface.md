# MidCloud Seedance 2.0 接口与示例

插件和提供商 ID 均为 `midcloud-seedance-20`。密钥字段 `apiKey` 由宿主注入 `Authorization: Bearer <token>`。创建和查询使用 `originPath: true`，只取渠道地址的协议、主机和端口。

| 用途 | 方法及路径 | MidCloud 文档 |
| --- | --- | --- |
| 获取模型 | `GET /v1/models` | [渠道模型列表](https://ai-mid-cloud.apifox.cn/523309727e0) |
| 创建任务 | `POST /doubao/api/v3/contents/generations/tasks` | [提交视频生成任务](https://ai-mid-cloud.apifox.cn/523601400e0) |
| 查询任务 | `GET /doubao/api/v3/contents/generations/tasks/{task_id}` | [查询视频任务状态](https://ai-mid-cloud.apifox.cn/523601401e0) |

## 创建请求

```json
{
  "model": "doubao-seedance-2-0-260128",
  "content": [
    {"type": "text", "text": "镜头缓慢靠近茶壶，保持壶身图案稳定"},
    {"type": "image_url", "role": "first_frame", "image_url": {"url": "https://cdn.example.com/teapot.jpg"}}
  ],
  "resolution": "720p",
  "ratio": "adaptive",
  "duration": 5,
  "generate_audio": false,
  "watermark": false
}
```

- `model` 必须是令牌可用的标准版、Fast 或 Mini 型号。可选值列在插件的模型参数中。
- `prompt` 为空时省略文本块。各类媒体按 `order` 排序。图片 `images` 支持单独首帧、首帧配尾帧和普通参考图。首尾帧各限一张，不能混入其他参考素材。普通参考图、主体图和风格图统一映射为 `reference_image`。
- 多模态参考最多 9 张图片、3 个视频和 3 个音频。`videos` 使用 `video_url` 和 `reference_video`，`audios` 使用 `audio_url` 和 `reference_audio`。音频必须搭配参考图片或视频。媒体地址放入对应的 `{ "url": "…" }` 对象。
- `aspectRatio` 映射到 `ratio`，默认 `adaptive`。`resolution` 转成小写，默认 `720p`。`generateAudio` 和 `watermark` 以布尔值写入请求顶层。
- `duration` 默认 5，常规值为 4 至 15 的整数。若请求明确指定智能时长 `-1`，插件会保留它。该值依赖网关版本，界面预设采用正数，费用以实际结算为准。
- 可在 `providerOptions.midcloud-seedance-20` 中按模型支持情况指定 `bitrate_mode`、`return_last_frame`、`seed`、`execution_expires_after`、`priority`、`safety_identifier` 和 `tools`，只发送已设置的字段。

## 响应

创建成功示例为 `{"id":"task_example","upstream_task_id":"cgt_example"}`。查询只使用 MidCloud 返回的 `id`，上游透传编号 `upstream_task_id` 仅供排查。没有状态的创建响应默认等待轮询。

```json
{
  "id": "task_example",
  "status": "succeeded",
  "content": {"video_url": "https://cdn.example.com/output.mp4"},
  "usage": {"completion_tokens": 108900, "total_tokens": 108900}
}
```

`processing` 和 `running` 表示处理中。`success` 和 `succeeded` 均表示成功。优先提取 `content.video_url`，兼容顶层 `video_url`，同时解析可选的 `content.last_frame_url` 和用量 `usage`。结果地址按临时链接处理，由宿主下载保存。失败时优先显示 `error.message`，再读取 `message`、`fail_reason` 或 `error.code`。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "midcloud-seedance-20",
  "name": "MidCloud 中转 Seedance 2.0 视频生成",
  "version": "1.0.1",
  "author": "中云",
  "description": "通过 MidCloud 方舟兼容接口创建和轮询 Seedance 2.0 标准版、Fast、Mini 视频任务。渠道地址填写 MidCloud 根域名，插件自动添加 /doubao。",
  "permissions": [
    "generation.run",
    "media.read"
  ],
  "configuration": {
    "fields": [
      {
        "name": "apiKey",
        "type": "secret",
        "label": "MidCloud API Token",
        "required": true
      }
    ]
  },
  "contributes": {
    "providers": [
      {
        "id": "midcloud-seedance-20",
        "label": "MidCloud 中转 Seedance 2.0 视频生成",
        "capabilities": [
          "video"
        ],
        "scopes": [
          "admin.system-channel",
          "user.custom-channel",
          "canvas",
          "creation",
          "agent"
        ],
        "baseUrl": "https://ai.mid-cloud.cn",
        "requiresPublicMediaUrls": true,
        "auth": {
          "type": "bearer",
          "field": "apiKey"
        },
        "videoReferences": {
          "layout": "content",
          "token": "参考图{n}"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "values": [
              "doubao-seedance-2-0-260128",
              "doubao-seedance-2-0-fast-260128",
              "doubao-seedance-2-0-mini-260615"
            ],
            "description": "使用当前 MidCloud 令牌可见的 Seedance 2.0 模型 ID。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": false,
            "mapping": "content[type=text].text",
            "description": "视频提示词，空白文本不写入 content。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "content[type=image_url]",
            "description": "首帧、首尾帧或参考图片。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "content[type=video_url]",
            "description": "使用 reference_video 角色。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "content[type=audio_url]",
            "description": "使用 reference_audio 角色，须同时提供参考图或视频。"
          },
          {
            "name": "aspectRatio",
            "type": "string",
            "required": false,
            "mapping": "ratio",
            "values": [
              "adaptive",
              "21:9",
              "16:9",
              "4:3",
              "1:1",
              "3:4",
              "9:16"
            ],
            "description": "输出画幅，默认 adaptive。"
          },
          {
            "name": "resolution",
            "type": "string",
            "required": false,
            "mapping": "resolution",
            "values": [
              "480p",
              "720p",
              "1080p"
            ],
            "description": "默认 720p，1080p 仅用于标准版。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration",
            "description": "4 至 15 秒，默认 5 秒。支持智能时长的网关可显式传 -1。"
          },
          {
            "name": "generateAudio",
            "type": "boolean",
            "required": false,
            "mapping": "generate_audio",
            "description": "是否生成音频。"
          },
          {
            "name": "watermark",
            "type": "boolean",
            "required": false,
            "mapping": "watermark",
            "description": "是否添加水印。"
          },
          {
            "name": "bitrate_mode",
            "type": "string",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-20.bitrate_mode",
            "description": "模型支持时指定码率模式，例如 high。"
          },
          {
            "name": "return_last_frame",
            "type": "boolean",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-20.return_last_frame",
            "description": "是否请求返回尾帧图片。"
          },
          {
            "name": "seed",
            "type": "integer",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-20.seed",
            "description": "随机种子。"
          },
          {
            "name": "execution_expires_after",
            "type": "integer",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-20.execution_expires_after",
            "description": "任务执行有效期，单位秒。"
          },
          {
            "name": "priority",
            "type": "integer",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-20.priority",
            "description": "模型支持的任务优先级。"
          },
          {
            "name": "safety_identifier",
            "type": "string",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-20.safety_identifier",
            "description": "不含直接个人信息的业务侧用户标识。"
          },
          {
            "name": "tools",
            "type": "array",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-20.tools",
            "description": "模型支持的工具列表。"
          }
        ],
        "requestBindings": [
          {
            "name": "model",
            "value": {
              "$trim": {
                "$ref": "request.model"
              }
            }
          },
          {
            "name": "resolution",
            "value": {
              "$lower": {
                "$trim": {
                  "$coalesce": [
                    {
                      "$ref": "request.output.resolution"
                    },
                    "720p"
                  ]
                }
              }
            }
          },
          {
            "name": "ratio",
            "value": {
              "$trim": {
                "$coalesce": [
                  {
                    "$ref": "request.output.aspectRatio"
                  },
                  "adaptive"
                ]
              }
            }
          },
          {
            "name": "duration",
            "value": {
              "$coalesce": [
                {
                  "$ref": "request.output.duration"
                },
                {
                  "$if": {
                    "condition": {
                      "$eq": [
                        {
                          "$trim": {
                            "$ref": "request.extra.videoSeconds"
                          }
                        },
                        "-1"
                      ]
                    },
                    "then": -1,
                    "else": 5
                  }
                }
              ]
            }
          },
          {
            "name": "firstFrames",
            "value": {
              "$len": {
                "$filter": {
                  "from": {
                    "$ref": "request.images"
                  },
                  "as": "image",
                  "where": {
                    "$eq": [
                      {
                        "$ref": "image.role"
                      },
                      "first_frame"
                    ]
                  }
                }
              }
            }
          },
          {
            "name": "lastFrames",
            "value": {
              "$len": {
                "$filter": {
                  "from": {
                    "$ref": "request.images"
                  },
                  "as": "image",
                  "where": {
                    "$eq": [
                      {
                        "$ref": "image.role"
                      },
                      "last_frame"
                    ]
                  }
                }
              }
            }
          }
        ],
        "validations": [
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.model"
                },
                [
                  "doubao-seedance-2-0-260128",
                  "doubao-seedance-2-0-fast-260128",
                  "doubao-seedance-2-0-mini-260615"
                ]
              ]
            },
            "message": "请使用 MidCloud 令牌可见的 Seedance 2.0 标准版、Fast 或 Mini 模型 ID"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.duration"
                },
                [
                  -1,
                  4,
                  5,
                  6,
                  7,
                  8,
                  9,
                  10,
                  11,
                  12,
                  13,
                  14,
                  15
                ]
              ]
            },
            "message": "Seedance 2.0 时长须为 4 至 15 秒的整数或 -1"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.ratio"
                },
                [
                  "adaptive",
                  "21:9",
                  "16:9",
                  "4:3",
                  "1:1",
                  "3:4",
                  "9:16"
                ]
              ]
            },
            "message": "Seedance 2.0 画幅须为 adaptive、21:9、16:9、4:3、1:1、3:4 或 9:16"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.resolution"
                },
                {
                  "$if": {
                    "condition": {
                      "$eq": [
                        {
                          "$ref": "bindings.model"
                        },
                        "doubao-seedance-2-0-260128"
                      ]
                    },
                    "then": [
                      "480p",
                      "720p",
                      "1080p"
                    ],
                    "else": [
                      "480p",
                      "720p"
                    ]
                  }
                }
              ]
            },
            "message": "Seedance 2.0 支持 480p 和 720p，1080p 仅适用于标准版"
          },
          {
            "assert": {
              "$or": [
                {
                  "$len": {
                    "$trim": {
                      "$ref": "request.prompt"
                    }
                  }
                },
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                {
                  "$len": {
                    "$ref": "request.videos"
                  }
                }
              ]
            },
            "message": "Seedance 2.0 至少需要提示词、图片或视频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                9
              ]
            },
            "message": "Seedance 2.0 最多支持 9 张图片"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.videos"
                  }
                },
                3
              ]
            },
            "message": "Seedance 2.0 最多支持 3 个参考视频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.audios"
                  }
                },
                3
              ]
            },
            "message": "Seedance 2.0 最多支持 3 个参考音频"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$len": {
                        "$ref": "request.audios"
                      }
                    },
                    0
                  ]
                },
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                {
                  "$len": {
                    "$ref": "request.videos"
                  }
                }
              ]
            },
            "message": "Seedance 2.0 参考音频需搭配参考图片或视频"
          },
          {
            "assert": {
              "$and": [
                {
                  "$lte": [
                    {
                      "$ref": "bindings.firstFrames"
                    },
                    1
                  ]
                },
                {
                  "$lte": [
                    {
                      "$ref": "bindings.lastFrames"
                    },
                    {
                      "$ref": "bindings.firstFrames"
                    }
                  ]
                }
              ]
            },
            "message": "Seedance 2.0 首帧和尾帧各限一张，指定尾帧时必须提供首帧"
          },
          {
            "assert": {
              "$or": [
                {
                  "$eq": [
                    {
                      "$ref": "bindings.firstFrames"
                    },
                    0
                  ]
                },
                {
                  "$eq": [
                    {
                      "$add": [
                        {
                          "$len": {
                            "$ref": "request.images"
                          }
                        },
                        {
                          "$len": {
                            "$ref": "request.videos"
                          }
                        },
                        {
                          "$len": {
                            "$ref": "request.audios"
                          }
                        }
                      ]
                    },
                    {
                      "$add": [
                        {
                          "$ref": "bindings.firstFrames"
                        },
                        {
                          "$ref": "bindings.lastFrames"
                        }
                      ]
                    }
                  ]
                }
              ]
            },
            "message": "Seedance 2.0 首尾帧不能与参考素材混用，请改用参考图模式"
          }
        ],
        "create": {
          "method": "POST",
          "path": "/doubao/api/v3/contents/generations/tasks",
          "originPath": true,
          "contentType": "application/json",
          "body": {
            "model": {
              "$ref": "bindings.model"
            },
            "content": {
              "$concatArrays": [
                {
                  "$if": {
                    "condition": {
                      "$len": {
                        "$trim": {
                          "$ref": "request.prompt"
                        }
                      }
                    },
                    "then": [
                      {
                        "type": "text",
                        "text": {
                          "$ref": "request.prompt"
                        }
                      }
                    ],
                    "else": []
                  }
                },
                {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$ref": "request.images"
                      }
                    },
                    "as": "media",
                    "in": {
                      "type": "image_url",
                      "image_url": {
                        "url": {
                          "$ref": "media.value"
                        }
                      },
                      "role": {
                        "$if": {
                          "condition": {
                            "$in": [
                              {
                                "$ref": "media.role"
                              },
                              [
                                "first_frame",
                                "last_frame"
                              ]
                            ]
                          },
                          "then": {
                            "$ref": "media.role"
                          },
                          "else": "reference_image"
                        }
                      }
                    }
                  }
                },
                {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$ref": "request.videos"
                      }
                    },
                    "as": "media",
                    "in": {
                      "type": "video_url",
                      "video_url": {
                        "url": {
                          "$ref": "media.value"
                        }
                      },
                      "role": "reference_video"
                    }
                  }
                },
                {
                  "$map": {
                    "from": {
                      "$sortByOrder": {
                        "$ref": "request.audios"
                      }
                    },
                    "as": "media",
                    "in": {
                      "type": "audio_url",
                      "audio_url": {
                        "url": {
                          "$ref": "media.value"
                        }
                      },
                      "role": "reference_audio"
                    }
                  }
                }
              ]
            },
            "duration": {
              "$ref": "bindings.duration"
            },
            "ratio": {
              "$ref": "bindings.ratio"
            },
            "resolution": {
              "$ref": "bindings.resolution"
            },
            "generate_audio": {
              "$coalesce": [
                {
                  "$ref": "request.output.generateAudio"
                },
                false
              ]
            },
            "watermark": {
              "$coalesce": [
                {
                  "$ref": "request.output.watermark"
                },
                false
              ]
            },
            "bitrate_mode": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-20.bitrate_mode"
              }
            },
            "return_last_frame": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-20.return_last_frame"
              }
            },
            "seed": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-20.seed"
              }
            },
            "execution_expires_after": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-20.execution_expires_after"
              }
            },
            "priority": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-20.priority"
              }
            },
            "safety_identifier": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-20.safety_identifier"
              }
            },
            "tools": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-20.tools"
              }
            }
          }
        },
        "poll": {
          "method": "GET",
          "path": "/doubao/api/v3/contents/generations/tasks/{{taskId}}",
          "originPath": true,
          "headers": {
            "Content-Type": "application/json"
          }
        },
        "response": {
          "taskId": {
            "$ref": "response.id"
          },
          "status": {
            "$ref": "response.status"
          },
          "messagePaths": [
            "error.message",
            "message",
            "fail_reason",
            "error.code"
          ],
          "errorPaths": [
            "error.code",
            "error.message"
          ],
          "videos": {
            "$coalesce": [
              {
                "$ref": "response.content.video_url"
              },
              {
                "$ref": "response.video_url"
              }
            ]
          },
          "images": {
            "$coalesce": [
              {
                "$ref": "response.content.last_frame_url"
              },
              {
                "$ref": "response.last_frame_url"
              }
            ]
          },
          "usage": {
            "$ref": "response.usage"
          },
          "resultEphemeral": true
        }
      }
    ]
  },
  "documentation": "<当前插件的完整 documentation，由 README.md 与 docs/interface.md 拼接而成；为避免 JSON 递归，此处不重复展开正文。>"
}
```
<!-- YINGCE_MANIFEST_CONTRACT_END -->
