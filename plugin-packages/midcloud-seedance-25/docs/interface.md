# MidCloud Seedance 2.5 接口与示例

插件与提供商 ID 均为 `midcloud-seedance-25`。渠道密钥通过 `Authorization: Bearer <token>` 发送。创建与轮询均使用 `originPath`，避免渠道地址中的版本号或 `/doubao` 重复拼接。

| 用途 | 方法和路径 | MidCloud 文档 |
| --- | --- | --- |
| 获取模型 | `GET /v1/models` | [渠道模型列表](https://ai-mid-cloud.apifox.cn/523309727e0) |
| 创建任务 | `POST /doubao/api/v3/contents/generations/tasks` | [提交视频生成任务](https://ai-mid-cloud.apifox.cn/523601400e0) |
| 查询任务 | `GET /doubao/api/v3/contents/generations/tasks/{task_id}` | [查询视频任务状态](https://ai-mid-cloud.apifox.cn/523601401e0) |

## 编辑视频

在统一请求的 `providerOptions.midcloud-seedance-25` 下设置 `omni_reference_task_type` 为 `edit` 并提供参考视频。插件会生成如下请求。

```json
{
  "model": "doubao-seedance-2-5-260628",
  "content": [
    {"type": "text", "text": "保持茶壶形状与运动轨迹，将背景换成浅灰色。"},
    {"type": "video_url", "role": "reference_video", "video_url": {"url": "https://cdn.example.com/teapot.mp4"}}
  ],
  "omni_reference_task_type": "edit",
  "ratio": "adaptive",
  "duration": -1,
  "resolution": "720p",
  "generate_audio": false,
  "watermark": false
}
```

普通文生视频只需要提示词和模型，缺省使用 5 秒、720p、`adaptive`。可显式传入 `-1` 让模型决定时长。文生视频和首尾帧模式会省略 `omni_reference_task_type`，即使设置了 `auto`。指定 `reference` 时需提供参考图、参考视频或参考音频。编辑和延展均要求参考视频并使用自适应画幅。编辑统一发送时长 `-1`，延展保留指定时长。

图片、视频及音频按各自顺序映射为 `image_url`、`video_url`、`audio_url`，使用公网可读的原始文件地址。首帧可单独使用，也可搭配尾帧。首尾帧模式自动采用 `adaptive`，不能混用其他参考媒体。多模态参考使用 `reference_image`、`reference_video`、`reference_audio`。可单独使用参考音频。

## 查询与结果

创建响应示例为 `{"id":"task_example","upstream_task_id":"cgt_example"}`。只用 MidCloud 的 `id` 轮询。创建响应没有状态时进入等待。以下示例中的视频和尾帧均为临时地址，宿主会下载并保存结果。

```json
{
  "id": "task_example",
  "status": "succeeded",
  "content": {
    "video_url": "https://cdn.example.com/output.mp4",
    "last_frame_url": "https://cdn.example.com/last.jpg"
  },
  "usage": {"total_tokens": 123}
}
```

也可解析顶层 `video_url` 和 `last_frame_url`。失败信息从 `error.message`、`message`、`fail_reason` 或 `error.code` 读取。排查分组或权限时保留请求 ID 并隐藏令牌、签名和个人信息。

<!-- YINGCE_MANIFEST_CONTRACT_START -->
## Manifest 完整接口定义

以下 JSON 与插件包内实际 `manifest.json` 逐字段一致，覆盖插件身份、权限、配置、鉴权、参数、校验、创建、Agent、查询、取消、结果下载、响应和 Agent 响应映射。`documentation` 字段的值就是当前完整文档；为避免文档在自身内部无限递归，JSON 中仅用等义占位文本表示正文。

```json
{
  "apiVersion": "yingce.plugin/v2",
  "id": "midcloud-seedance-25",
  "name": "MidCloud 中转 Seedance 2.5 视频生成",
  "version": "1.0.0",
  "author": "中云",
  "description": "通过 MidCloud 方舟兼容接口创建和查询 Seedance 2.5 标准版与 Flash 任务。支持文生视频、首尾帧、多模态参考、视频编辑和延展。",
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
        "id": "midcloud-seedance-25",
        "label": "MidCloud 中转 Seedance 2.5 视频生成",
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
          "token": "参考图{n}",
          "dramaTailFrame": "reference-image"
        },
        "parameters": [
          {
            "name": "model",
            "type": "string",
            "required": true,
            "mapping": "model",
            "values": [
              "doubao-seedance-2-5-260628",
              "doubao-seedance-2-5-flash-261115"
            ],
            "description": "使用当前 MidCloud 令牌可见的 Seedance 2.5 模型 ID。"
          },
          {
            "name": "prompt",
            "type": "string",
            "required": false,
            "mapping": "content[type=text].text",
            "description": "视频提示词，纯媒体任务可省略。"
          },
          {
            "name": "images",
            "type": "media[]",
            "required": false,
            "mapping": "content[type=image_url]",
            "description": "单独首帧、首尾帧或普通参考图。标准版最多 30 张，Flash 最多 10 张。"
          },
          {
            "name": "videos",
            "type": "media[]",
            "required": false,
            "mapping": "content[type=video_url]",
            "description": "使用 reference_video 角色。标准版最多 10 个，Flash 最多 5 个。"
          },
          {
            "name": "audios",
            "type": "media[]",
            "required": false,
            "mapping": "content[type=audio_url]",
            "description": "使用 reference_audio 角色，可单独传入。标准版最多 10 个，Flash 最多 5 个。"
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
            "description": "默认 adaptive，首尾帧、编辑和延展任务自动使用 adaptive。"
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
            "description": "默认 720p。标准版支持 480p、720p、1080p，Flash 支持 480p、720p。"
          },
          {
            "name": "duration",
            "type": "integer",
            "required": false,
            "mapping": "duration",
            "description": "默认 5 秒，可选 4 至 30 秒或 -1。编辑任务固定发送 -1。"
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
            "mapping": "providerOptions.midcloud-seedance-25.bitrate_mode",
            "description": "模型支持时指定码率模式，例如 high。"
          },
          {
            "name": "return_last_frame",
            "type": "boolean",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-25.return_last_frame",
            "description": "是否请求返回尾帧图片。"
          },
          {
            "name": "execution_expires_after",
            "type": "integer",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-25.execution_expires_after",
            "description": "任务执行有效期，单位秒。"
          },
          {
            "name": "priority",
            "type": "integer",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-25.priority",
            "description": "模型支持的任务优先级。"
          },
          {
            "name": "safety_identifier",
            "type": "string",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-25.safety_identifier",
            "description": "不含直接个人信息的业务侧用户标识。"
          },
          {
            "name": "omni_reference_task_type",
            "type": "string",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-25.omni_reference_task_type",
            "description": "全模态任务类型：auto、reference、edit 或 extend。",
            "values": [
              "auto",
              "reference",
              "edit",
              "extend"
            ]
          },
          {
            "name": "output_format",
            "type": "string",
            "required": false,
            "mapping": "providerOptions.midcloud-seedance-25.output_format",
            "description": "Seedance 2.5 输出格式：mp4 或 mov。",
            "values": [
              "mp4",
              "mov"
            ]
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
          },
          {
            "name": "mediaCount",
            "value": {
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
            }
          },
          {
            "name": "hasReferences",
            "value": {
              "$gt": [
                {
                  "$ref": "bindings.mediaCount"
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
          },
          {
            "name": "taskType",
            "value": {
              "$trim": {
                "$ref": "request.providerOptions.midcloud-seedance-25.omni_reference_task_type"
              }
            }
          },
          {
            "name": "duration",
            "value": {
              "$if": {
                "condition": {
                  "$eq": [
                    {
                      "$ref": "bindings.taskType"
                    },
                    "edit"
                  ]
                },
                "then": -1,
                "else": {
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
              }
            }
          },
          {
            "name": "ratio",
            "value": {
              "$if": {
                "condition": {
                  "$or": [
                    {
                      "$gt": [
                        {
                          "$ref": "bindings.firstFrames"
                        },
                        0
                      ]
                    },
                    {
                      "$in": [
                        {
                          "$ref": "bindings.taskType"
                        },
                        [
                          "edit",
                          "extend"
                        ]
                      ]
                    }
                  ]
                },
                "then": "adaptive",
                "else": {
                  "$trim": {
                    "$coalesce": [
                      {
                        "$ref": "request.output.aspectRatio"
                      },
                      "adaptive"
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
                  "doubao-seedance-2-5-260628",
                  "doubao-seedance-2-5-flash-261115"
                ]
              ]
            },
            "message": "请使用 MidCloud 令牌可见的 Seedance 2.5 标准版或 Flash 模型 ID"
          },
          {
            "assert": {
              "$in": [
                {
                  "$ref": "bindings.taskType"
                },
                [
                  "",
                  "auto",
                  "reference",
                  "edit",
                  "extend"
                ]
              ]
            },
            "message": "Seedance 2.5 任务类型须为 auto、reference、edit 或 extend"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$eq": [
                      {
                        "$ref": "bindings.taskType"
                      },
                      "reference"
                    ]
                  }
                },
                {
                  "$ref": "bindings.hasReferences"
                }
              ]
            },
            "message": "Seedance 2.5 的 reference 模式需要参考图、参考视频或参考音频。文生视频和首尾帧请留空或使用 auto"
          },
          {
            "assert": {
              "$or": [
                {
                  "$not": {
                    "$in": [
                      {
                        "$ref": "bindings.taskType"
                      },
                      [
                        "edit",
                        "extend"
                      ]
                    ]
                  }
                },
                {
                  "$gt": [
                    {
                      "$len": {
                        "$ref": "request.videos"
                      }
                    },
                    0
                  ]
                }
              ]
            },
            "message": "Seedance 2.5 编辑或延展必须提供参考视频"
          },
          {
            "assert": {
              "$in": [
                {
                  "$coalesce": [
                    {
                      "$ref": "request.providerOptions.midcloud-seedance-25.output_format"
                    },
                    "mp4"
                  ]
                },
                [
                  "mp4",
                  "mov"
                ]
              ]
            },
            "message": "Seedance 2.5 输出格式须为 mp4 或 mov"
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
                  15,
                  16,
                  17,
                  18,
                  19,
                  20,
                  21,
                  22,
                  23,
                  24,
                  25,
                  26,
                  27,
                  28,
                  29,
                  30
                ]
              ]
            },
            "message": "Seedance 2.5 时长须为 4 至 30 秒的整数或 -1"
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
            "message": "Seedance 2.5 画幅须为 adaptive、21:9、16:9、4:3、1:1、3:4 或 9:16"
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
                        "doubao-seedance-2-5-260628"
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
            "message": "Seedance 2.5 支持 480p 和 720p，1080p 仅适用于标准版"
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
                  "$ref": "bindings.mediaCount"
                }
              ]
            },
            "message": "Seedance 2.5 至少需要提示词、图片、视频或音频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.images"
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$eq": [
                        {
                          "$ref": "bindings.model"
                        },
                        "doubao-seedance-2-5-flash-261115"
                      ]
                    },
                    "then": 10,
                    "else": 30
                  }
                }
              ]
            },
            "message": "Seedance 2.5 标准版最多 30 张图片，Flash 最多 10 张图片"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.videos"
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$eq": [
                        {
                          "$ref": "bindings.model"
                        },
                        "doubao-seedance-2-5-flash-261115"
                      ]
                    },
                    "then": 5,
                    "else": 10
                  }
                }
              ]
            },
            "message": "Seedance 2.5 标准版最多 10 个参考视频，Flash 最多 5 个参考视频"
          },
          {
            "assert": {
              "$lte": [
                {
                  "$len": {
                    "$ref": "request.audios"
                  }
                },
                {
                  "$if": {
                    "condition": {
                      "$eq": [
                        {
                          "$ref": "bindings.model"
                        },
                        "doubao-seedance-2-5-flash-261115"
                      ]
                    },
                    "then": 5,
                    "else": 10
                  }
                }
              ]
            },
            "message": "Seedance 2.5 标准版最多 10 个参考音频，Flash 最多 5 个参考音频"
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
            "message": "Seedance 2.5 首帧和尾帧各限一张，指定尾帧时必须提供首帧"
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
                  "$not": {
                    "$ref": "bindings.hasReferences"
                  }
                }
              ]
            },
            "message": "Seedance 2.5 首尾帧不能与参考素材混用，请改用参考图模式"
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
                "$ref": "request.providerOptions.midcloud-seedance-25.bitrate_mode"
              }
            },
            "return_last_frame": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-25.return_last_frame"
              }
            },
            "execution_expires_after": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-25.execution_expires_after"
              }
            },
            "priority": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-25.priority"
              }
            },
            "safety_identifier": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-25.safety_identifier"
              }
            },
            "omni_reference_task_type": {
              "$omitEmpty": {
                "$if": {
                  "condition": {
                    "$ref": "bindings.hasReferences"
                  },
                  "then": {
                    "$ref": "bindings.taskType"
                  },
                  "else": null
                }
              }
            },
            "output_format": {
              "$omitEmpty": {
                "$ref": "request.providerOptions.midcloud-seedance-25.output_format"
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
