# 视频生成 API 接入文档

本服务在 `/v1/videos` 提供与 OpenAI Sora 兼容的视频任务接口，同时通过同一入口接入火山引擎豆包 Seedance。调用方只需一套提交 + 轮询逻辑，按 `model` 切换供应商。

- 提交：`POST /v1/videos`
- 查询：`GET /v1/videos/{id}`
- 下载：`GET /v1/videos/{id}/content`
- 重制：`POST /v1/videos/{id}/remix`（仅 Sora）

所有接口都要求请求头带 API Key，服务端不会在响应中回显 Key。

---

## 1. 鉴权

在控制台创建 API Key（形如 `sk-...`），每次请求携带：

```http
Authorization: Bearer sk-your-api-key
```

Key 绑定到具体用户和分组。Key 无效、被删除或所属用户被禁用时返回 `401`；Key 有效但额度不足、模型分组无权限时返回 `403`。

---

## 2. 提交任务

```http
POST /v1/videos
Authorization: Bearer sk-your-api-key
Content-Type: application/json
```

### 2.1 通用参数

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `model` | string | 是 | 视频模型名，见第 5 节模型表 |
| `prompt` | string | 见说明 | 文本提示词。Sora 必填；Seedance 在有参考图片/视频时可省略 |
| `seconds` | number | 否 | 视频时长（秒）。也可用别名 `duration` |
| `size` | string | 否 | 输出尺寸或分辨率档位，取值随模型不同 |
| `input_reference` | string | 否 | 参考图片 URL（Sora）；用于图生视频 |
| `metadata` | object | 否 | 供应商扩展参数，见 2.3、2.4 |

补充：

- `seconds` 与 `duration` 同时出现时以 `seconds` 为准。
- Sora 的 `seconds` 接受 `1`–`3600` 的整数；`4`、`8`、`12` 是常见档位，最终以上游为准。
- Seedance 的 `seconds` 为整数 `1`–模型上限，或 `-1` 表示由模型自选时长（详见 2.4）。
- 不传 `seconds` 时，Sora 按 4 秒预估计费；Seedance 按模型最长时长预估计费，完成后按实际时长多退少补。

### 2.2 Sora 参数

`model` 取 `sora-2` 或 `sora-2-pro`。

- `size` 推荐值：`720x1280`、`1280x720`、`1792x1024`、`1024x1792`。
- 图生视频：推荐用 `multipart/form-data` 上传，文件字段名为 `input_reference`（只允许一个文件），其余参数作为普通表单字段；JSON 请求里的 `input_reference` URL 会被透传给上游，是否接受取决于渠道实现。
- `metadata` 会原样透传给上游，可放供应商自定义字段（例如质量档位）。

JSON 示例：

```json
{
  "model": "sora-2",
  "prompt": "A paper boat drifting down a rainy street, cinematic lighting",
  "seconds": 8,
  "size": "1280x720"
}
```

图生视频示例：

```json
{
  "model": "sora-2-pro",
  "prompt": "Slow camera push-in on the subject",
  "seconds": 8,
  "size": "720x1280",
  "input_reference": "https://example.com/reference.png"
}
```

### 2.3 Seedance 参数差异

Seedance 走同一个 `POST /v1/videos`，但扩展参数要放进 `metadata`，提交给上游时会被展开为火山方舟参数。

| 字段 | 位置 | 说明 |
| --- | --- | --- |
| `metadata.resolution` | metadata | 分辨率档位：`480p`、`720p`、`1080p`、`4k`（按模型支持范围） |
| `size` | 顶层 | 也可传 `720p` 这类档位，或 `1280x720` 尺寸；优先级低于 `metadata.resolution` |
| `images` | 顶层 | 参考图片 URL 数组，用于图生视频 |
| `metadata.content` | metadata | 火山方舟 `content` 数组，可放 `image_url` / `video_url` / `text` 条目 |
| `metadata.generate_audio` | metadata | 是否生成音频，仅 Seedance 1.5 pro 支持；默认 `true` |
| `seconds` | 顶层 | 整数，或 `-1` 由模型自选 |

Seedance 使用说明：

- 参考素材必须用 URL，且为上游可访问的地址。该入口不接受 `multipart/form-data` 上传文件。
- 参考视频通过 `metadata.content` 传入，例如 `{"type":"video_url","video_url":{"url":"https://.../input.mp4"}}`；带参考视频时按视频生视频计费。
- `prompt` 在有参考图片/视频时可以省略；纯文生视频时必填。
- 不传 `resolution`/`size` 时，按模型支持的最高可用档位预估计费（fast/mini 为 720p，其余最高到 1080p），完成后按实际输出多退少补。
- `resolution`/`size` 显式传了就必须是该模型支持的档位，或合法的 `宽x高`（如 `1280x720`）；写错（如 `999p`、`1280x`）会直接返回 `400`，错误信息会列出该模型允许的档位，不会静默按默认档计费。
- 不支持 Sora 的 `input_reference` 文件上传语义；图生视频请用 `images` 或 `metadata.content`。

Seedance 图生视频示例：

```json
{
  "model": "doubao-seedance-2-0-260128",
  "prompt": "让画面里的海浪缓慢推向沙滩",
  "seconds": 5,
  "images": ["https://example.com/first-frame.png"],
  "metadata": {
    "resolution": "720p"
  }
}
```

Seedance 带参考视频示例：

```json
{
  "model": "doubao-seedance-2-5-260628",
  "prompt": "延续参考视频的运镜，换成黄昏色调",
  "seconds": 9,
  "metadata": {
    "resolution": "1080p",
    "content": [
      {"type": "video_url", "video_url": {"url": "https://example.com/reference.mp4"}}
    ],
    "generate_audio": false
  }
}
```

### 2.4 提交响应

成功返回 `200`，body 为 OpenAI 风格视频对象：

```json
{
  "id": "task_xxxxxxxx",
  "object": "video",
  "model": "sora-2",
  "status": "queued",
  "progress": 0,
  "created_at": 1795000000
}
```

拿到 `id` 后按第 3 节轮询。任务 ID 只在当前 API Key 所属用户名下可查询。

### 2.5 Sora 重制

```http
POST /v1/videos/{id}/remix
Authorization: Bearer sk-your-api-key
Content-Type: application/json
```

body 为 JSON，至少包含 `model` 和 `prompt`，可带 `seconds`、`size`。仅 Sora 模型支持；会以原视频为底重新生成。重制任务的计费规则与新建任务相同。

---

## 3. 轮询任务

```http
GET /v1/videos/{id}
Authorization: Bearer sk-your-api-key
```

响应示例（进行中）：

```json
{
  "id": "task_xxxxxxxx",
  "object": "video",
  "model": "sora-2",
  "status": "in_progress",
  "progress": 40,
  "created_at": 1795000000
}
```

完成：

```json
{
  "id": "task_xxxxxxxx",
  "object": "video",
  "model": "sora-2",
  "status": "completed",
  "progress": 100,
  "created_at": 1795000000,
  "completed_at": 1795000123
}
```

失败：

```json
{
  "id": "task_xxxxxxxx",
  "object": "video",
  "model": "sora-2",
  "status": "failed",
  "progress": 100,
  "created_at": 1795000000,
  "completed_at": 1795000100,
  "error": {
    "code": "video_generation_failed",
    "message": "The video generation task failed."
  }
}
```

### 状态机

| `status` | 含义 | 是否终态 |
| --- | --- | --- |
| `queued` | 已受理，排队中 | 否 |
| `in_progress` | 生成中 | 否 |
| `completed` | 成功，可下载 | 是 |
| `failed` | 失败，`error` 给出原因 | 是 |

- `progress` 为 0–100 的整数。
- 查询不存在的任务返回 `400`，`code` 为 `task_not_exist`。
- 建议轮询间隔 3–5 秒并做指数退避；不要超过每秒 1 次的固定频率。
- 成功任务的结果地址通过第 4 节的 content 接口获取，响应里不直接返回裸视频 URL。

---

## 4. 下载结果

```http
GET /v1/videos/{id}/content
Authorization: Bearer sk-your-api-key
```

- 成功返回视频字节流，`Content-Type` 通常为 `video/mp4`；上游支持 `Range` 时网关会透传断点续传和 `HEAD`。
- 任务尚未完成时返回 `400`。
- 任务不存在返回 `404`；结果已过期或上游已删除返回 `410`。
- 上游临时不可用返回 `502`/`503`/`504`，可按响应头 `Retry-After` 重试。

---

## 5. 支持的模型

### Sora

| 模型 | 说明 | 尺寸建议 |
| --- | --- | --- |
| `sora-2` | 标准档 | `720x1280`、`1280x720`、`1792x1024`、`1024x1792` |
| `sora-2-pro` | 高画质档，单价高于标准档 | 同上 |

### Seedance

| 模型 | 分辨率档位 | 最长时长（秒） | 参考视频 |
| --- | --- | --- | --- |
| `doubao-seedance-1-0-pro-250528` | 480p / 720p / 1080p | 12 | 否 |
| `doubao-seedance-1-0-lite-t2v` | 480p / 720p / 1080p | 12 | 否 |
| `doubao-seedance-1-0-lite-i2v` | 480p / 720p / 1080p | 12 | 否 |
| `doubao-seedance-1-5-pro-251215` | 480p / 720p / 1080p | 12 | 否（支持音频） |
| `doubao-seedance-2-0-260128` | 480p / 720p / 1080p / 4k | 15 | 是 |
| `doubao-seedance-2-0-fast-260128` | 480p / 720p | 15 | 是 |
| `doubao-seedance-2-0-mini-260615` | 480p / 720p | 15 | 是 |
| `doubao-seedance-2-5-260628` | 480p / 720p / 1080p | 30 | 是 |

模型名可能随渠道映射变化，以控制台模型列表为准；请求不支持的模型或分辨率档位会返回 `400`。

---

## 6. 错误码

认证与权限错误 body：

```json
{"success": false, "message": "Unauthorized, invalid token"}
```

任务与业务错误 body：

```json
{"code": "task_not_exist", "message": "task_not_exist", "data": null}
```

| HTTP | 常见 `code` | 含义与处理 |
| --- | --- | --- |
| `400` | `invalid_request_error` | 参数不合法、模型不支持、Seedance 分辨率档位写错/不受支持、传了 multipart 文件等；修正请求后重试 |
| `400` | `sensitive_words_detected` | 触发本地敏感词拦截，未发往上游、不扣费；调整提示词 |
| `400` | `model_price_error` | 模型价格/计费表达式未配置或与用量字段不匹配；联系管理员 |
| `400` | `task_not_exist` | 查询的任务不存在或不属于当前账号 |
| `401` | — | 缺少或无效 API Key |
| `403` | `insufficient_user_quota` | 额度不足；充值或调整额度后重试 |
| `403` | — | 分组无权使用该模型 |
| `404` | — | 下载结果时任务不存在 |
| `410` | — | 结果已过期，无法下载 |
| `429` | — | 触发频率限制；按 `Retry-After` 退避 |
| `502` / `503` / `504` | — | 上游异常、繁忙或超时；可有限次重试 |

说明：

- 敏感词拦截是确定性的，网关会标记为不重试，也不会向上游重放。
- 提交接口可能因为渠道重试而耗时较久（通常不超过数十秒），请设置足够的客户端超时（建议 ≥ 120 秒）。

---

## 7. 计费口径

网关采用「提交时预扣、完成时差额结算」：

1. **提交**：根据请求参数估算费用并预扣额度；预扣失败直接返回 `403`，不会提交上游。
2. **完成**：按上游返回的实际用量重新计算；多扣的退还，少扣的补扣（补扣发生在任务成功时）。
3. **失败**：任务最终失败时全额退还预扣额度。
4. **本地拒绝**：敏感词等本地拦截在提交上游前返回 `400`，不产生扣费。
5. 分组倍率、用户分组倍率会参与最终额度计算。

### Sora

- 按秒计费：单价（美元/秒）× 实际时长 × 分组倍率。
- `sora-2` 与 `sora-2-pro` 单价不同（例如 0.3 与 0.5 美元/秒，以控制台配置为准）。
- 未传 `seconds` 时按 4 秒预扣；上游最终时长不同则差额结算。
- `size` 不改变单价时不影响费用；若价格配置按尺寸分档，则按档位计价。

### Seedance

- 按 token 计费，token 由时长、分辨率和输入视频共同决定。
- 估算公式：`tokens ≈ 输出秒数 × 宽 × 高 × 24 / 1024`，宽高取对应档位的上限（480p 为 854×480，720p 为 1280×720，1080p 为 1920×1080，4k 为 3840×2160）。
- 带参考视频时按视频生视频 token 计价；带音频输出（Seedance 1.5 pro）按有声档计价。
- 提交时按请求时长和分辨率预扣；完成时用上游返回的实际 token 数和实际分辨率结算差额。
- `seconds = -1` 或未传时长时按模型最长时长预扣，完成后多退少补；因此建议明确传时长，避免预扣偏高。

具体单价以控制台「模型价格」页面为准，文档不固化价格。

---

## 8. 完整 curl 示例

### 8.1 提交并轮询（Sora）

```bash
API_KEY="sk-your-api-key"
BASE="https://your-gateway.example.com"

# 1) 提交
TASK_ID=$(curl -sS -X POST "$BASE/v1/videos" \
  -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "sora-2",
    "prompt": "A paper boat drifting down a rainy street",
    "seconds": 8,
    "size": "1280x720"
  }' | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')

echo "task: $TASK_ID"

# 2) 轮询
while true; do
  RESP=$(curl -sS "$BASE/v1/videos/$TASK_ID" \
    -H "Authorization: Bearer $API_KEY")
  STATUS=$(printf '%s' "$RESP" | sed -n 's/.*"status":"\([^"]*\)".*/\1/p')
  echo "$RESP"

  case "$STATUS" in
    completed)
      curl -sS -L "$BASE/v1/videos/$TASK_ID/content" \
        -H "Authorization: Bearer $API_KEY" -o video.mp4
      echo "saved video.mp4"
      break
      ;;
    failed)
      echo "task failed"
      break
      ;;
  esac
  sleep 4
done
```

### 8.2 提交（Seedance）

```bash
curl -sS -X POST "$BASE/v1/videos" \
  -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "doubao-seedance-2-0-260128",
    "prompt": "让画面里的海浪缓慢推向沙滩",
    "seconds": 5,
    "images": ["https://example.com/first-frame.png"],
    "metadata": {"resolution": "720p"}
  }'
```

---

## 9. 常见问题

**Q：提交返回 400 `sensitive_words_detected`，会扣费吗？**
不会。该拦截在本地完成，不请求上游，也不预扣额度。

**Q：任务一直 `queued` 或 `in_progress` 很久？**
上游排队或生成较慢，属正常现象；超过 30 分钟仍无变化可以联系管理员排查。轮询请带退避，避免触发 `429`。

**Q：`task_not_exist` 但 ID 没写错？**
任务 ID 与创建它的 API Key 所属用户绑定，换 Key 或换账号查不到；另外被清理的历史任务也会查不到。

**Q：为什么最终扣费和提交时显示的不一样？**
这是差额结算：Sora 按上游返回的实际时长，Seedance 按上游返回的实际 token 和分辨率。任务失败会全额退还预扣额度。

**Q：Seedance 能不能直接上传图片文件？**
不能。`/v1/videos` 对 Seedance 只接受 URL；请先把图片上传到上游可访问的对象存储，再通过 `images` 或 `metadata.content` 传 URL。Sora 支持 `input_reference` 文件上传。

**Q：Seedance 分辨率写错了会怎样？**
会返回 `400`，错误信息列出该模型允许的档位（如 `doubao-seedance-2-0-mini-260615 resolution must be one of 480p, 720p`）。只有完全不传 `resolution`/`size` 时才会按默认档预估计费。

**Q：同一个提示词两次提交会去重吗？**
不会。每次提交都会创建独立任务并分别计费。

**Q：如何拿到视频直链做前端播放？**
通过 `GET /v1/videos/{id}/content` 代理下载，或由后端转存到自己的对象存储后分发。接口不保证返回长期有效的裸 URL。
