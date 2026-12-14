# 中转接口限流说明

本文说明 `/v1`、`/v1beta` 中转接口的按 IP 限流与无效令牌限流。两套限流都只作用于中转面，不改变 `/api` 控制台的 `GlobalAPIRateLimit`，也不影响按用户/分组的 `ModelRequestRateLimit`。

## 1. 中转入口全局限流

所有中转入口按客户端 IP 计数，使用独立桶（Redis mark `RL`），不会与 `/api` 的 `GA` 桶互相消耗：

- `/v1/models`、`/v1/models/:model`
- `/v1beta/models`、`/v1beta/openai/models`
- `/v1` 下的 chat/completions、responses、embeddings、audio、images 等
- `/v1/video/generations`、`/v1/videos/*`
- `/v1/tasks/*`
- `/v1beta/models/*path`
- 任务插件协议入口：`/v1/videos`、`/v1/images/*`、`/v1/responses` 等

请求在鉴权之前计数，因此无效令牌的请求也会占用该 IP 的中转预算；同时无效令牌还会额外计入下一节的失败窗口。

### 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `RELAY_RATE_LIMIT_ENABLE` | `true` | 是否启用中转全局限流 |
| `RELAY_RATE_LIMIT` | `600` | 窗口内允许的请求数 |
| `RELAY_RATE_LIMIT_DURATION` | `60` | 窗口长度（秒） |

窗口语义：

- 内存模式（默认，无 Redis）：滑动窗口，窗口内最多 `RELAY_RATE_LIMIT` 次。
- Redis 模式：固定窗口计数（与现有 limiter 一致），窗口边界可能产生短暂的双倍突发。

## 2. 无效令牌限流

`TokenAuth` 在令牌校验失败并即将返回 `401` 时，按客户端 IP 计入失败窗口：

- 只统计“请求确实携带了 token，但 token 无效/过期/被禁用”的情况。
- 未携带 token 的请求仍返回普通 `401`，不计数。
- 用户被封禁返回 `403`，不计数。
- 数据库错误返回 `500`，不计数。
- 超过阈值后，同一 IP 的后续无效令牌请求返回 `429`，而不是继续 `401`。

### 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `AUTH_FAILURE_RATE_LIMIT` | `30` | 窗口内允许的无效令牌次数 |
| `AUTH_FAILURE_RATE_LIMIT_DURATION` | `60` | 窗口长度（秒） |

## 3. 429 响应

中转面的 429 使用 OpenAI 兼容错误体，并带 `Retry-After`（秒）：

```http
HTTP/1.1 429 Too Many Requests
Retry-After: 60

{
  "error": {
    "message": "You have reached the request limit: maximum 600 requests in 1 minutes",
    "type": "new_api_error",
    "code": "rate_limit_exceeded"
  }
}
```

- 内存模式无法得知窗口剩余时间，`Retry-After` 使用完整窗口长度（保守上界）。
- Redis 模式返回当前窗口的剩余 TTL。

## 4. 与既有 limiter 的关系

- `/api` 的 `GlobalAPIRateLimit`（`GA`）行为不变。
- 按用户/分组的 `ModelRequestRateLimit`（`MRRL`/`MRRLS`）行为不变，仍在中转鉴权之后执行。
- 两套新限流均使用独立 mark（`RL`、`AF`），关闭或调大它们不会影响既有 limiter 的额度。
- 无效令牌限流在 Redis 异常时记录日志并放行（fail open），避免鉴权链路整体不可用；中转全局限流在 Redis 异常时沿用既有做法返回 `500`。

## 5. 部署建议

- 线上无 Redis 时直接使用内存路径；多节点部署时每个节点独立计数，实际总阈值约为“单节点阈值 × 节点数”。
- 使用 Redis 时所有节点共享同一计数。
- 调整阈值后重启服务生效（环境变量在启动时读取）。
