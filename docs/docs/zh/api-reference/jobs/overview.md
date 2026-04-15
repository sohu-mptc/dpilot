# 作业 API 概览

## 简介

本文档介绍 DPilot 中“作业”相关 API 的通用约定、资源模型和共享规则。

作业 API 对应后端实现见：

- `server/pkg/core/httpserver/http_server.go`
- `server/pkg/core/httpserver/handlers/job_handler.go`

当前共包含 8 个接口：

- `GET /v1/api/jobs`
- `POST /v1/api/jobs`
- `PUT /v1/api/jobs/:id`
- `DELETE /v1/api/jobs/:id`
- `POST /v1/api/jobs/:id/status`
- `POST /v1/api/jobs/batch-delete`
- `GET /v1/api/jobs/:jobId/progress`
- `GET /v1/api/jobs/:jobId/progress-list`

## 基础信息

### 基础路径

`/v1/api`

### 鉴权方式

作业相关接口均位于 JWT 认证路由组下，请求需要携带：

```http
Authorization: Bearer <token>
```

未携带有效 Token 时，请求会在中间件层被拒绝。

### 团队上下文

请求可通过 `X-Current-Team` 请求头指定当前团队上下文：

```http
X-Current-Team: data-platform
```

当该请求头存在时：

- 作业列表按当前团队过滤
- 创建作业时会把当前团队写入作业记录
- 修改、删除、状态更新、进度查询都会进行团队权限校验

当该请求头不存在时：

- 列表接口会返回全部作业
- 创建的作业 `team_name` 可能为空

## 资源模型

### 作业对象

作业接口返回的核心资源字段如下：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | integer | 作业 ID |
| `title` | string | 作业标题 |
| `content` | string | 作业配置内容，通常为 `job.yaml` 文本 |
| `created_by` | string | 创建人用户名 |
| `created_at` | string | 创建时间 |
| `updated_at` | string | 更新时间 |
| `status` | integer | 作业状态 |
| `team_name` | string | 所属团队 |

示例：

```json
{
  "id": 12,
  "title": "用户情感分析作业",
  "content": "source:\n  type: postgres\n  ip: 10.0.0.1\n  ...",
  "created_by": "alice",
  "created_at": "2026-03-30T10:15:00+08:00",
  "updated_at": "2026-03-30T10:20:00+08:00",
  "status": 0,
  "team_name": "data-platform"
}
```

### 分页对象

列表接口响应中的 `pagination` 字段结构如下：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `page` | integer | 当前页码 |
| `page_size` | integer | 每页条数 |
| `total` | integer | 总记录数 |
| `total_page` | integer | 总页数 |

## 作业状态

| 状态值 | 含义 |
| --- | --- |
| `0` | 停止 |
| `1` | 运行 |

说明：

- 创建作业后默认状态为 `0`
- 状态切换通过独立接口 `POST /jobs/:id/status` 完成
- 运行中的作业不能通过更新接口修改 `content`

## 通用行为约定

### 配置校验

创建和更新作业时，后端会对 `content` 字段进行作业配置校验。

校验失败时，接口返回：

- `error`
- `details`

示例：

```json
{
  "error": "作业配置验证失败",
  "details": [
    "source.type 必须是 mysql、postgres 或 doris",
    "至少需要一个 transform"
  ]
}
```

`content` 的结构说明见：

- [/user-manual/features/job-structure](../../user-manual/features/job-structure.md)

### 团队权限约束

当请求带有 `X-Current-Team` 且目标作业归属其他团队时，接口会返回 `403`。

典型场景：

- 修改其他团队的作业
- 删除其他团队的作业
- 更新其他团队的作业状态
- 查看其他团队的执行进度

### 运行状态约束

作业处于运行状态时，不能直接更新作业内容。

典型错误响应：

```json
{
  "error": "作业正在运行，无法修改"
}
```

## 通用响应风格

### 成功响应

不同接口的成功响应会包含以下一种或多种字段：

- `message`
- `data`
- `pagination`
- `success_count`
- `failed_count`
- `failed_jobs`

### 错误响应

作业接口当前主要返回如下错误类型：

| 状态码 | 说明 |
| --- | --- |
| `400` | 请求参数错误、状态值非法或业务校验失败 |
| `403` | 无权限访问其他团队的作业 |
| `404` | 作业不存在 |
| `500` | 服务端处理失败 |

常见错误响应示例：

```json
{
  "error": "无效的作业ID"
}
```

```json
{
  "error": "无权限删除其他团队的作业"
}
```

## 快速导航

- [作业管理](./management.md)
- [作业运行控制](./lifecycle.md)
- [作业执行进度](./progress.md)
