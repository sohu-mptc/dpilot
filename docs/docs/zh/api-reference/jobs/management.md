# 作业管理 API

## 简介

本文档覆盖作业的增删改查与批量删除接口。

包含以下端点：

- `GET /v1/api/jobs`
- `POST /v1/api/jobs`
- `PUT /v1/api/jobs/:id`
- `DELETE /v1/api/jobs/:id`
- `POST /v1/api/jobs/batch-delete`

通用约定见：

- [作业 API 概览](./overview.md)

## 获取作业列表

### 接口

`GET /v1/api/jobs`

### 查询参数

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `page` | integer | 否 | 页码，默认 `1` |
| `page_size` | integer | 否 | 每页数量，默认 `10`，最大 `100` |
| `status` | integer | 否 | 按作业状态过滤，支持 `0` 或 `1` |

### 请求头

| 请求头 | 必填 | 说明 |
| --- | --- | --- |
| `Authorization` | 是 | JWT Token |
| `X-Current-Team` | 否 | 当前团队上下文 |

### 请求示例

```bash
curl "http://localhost:10030/v1/api/jobs?page=1&page_size=10&status=1" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "X-Current-Team: data-platform"
```

### 成功响应示例

```json
{
  "data": [
    {
      "id": 12,
      "title": "用户情感分析作业",
      "content": "source:\n  type: postgres\n  ip: 10.0.0.1\n  ...",
      "created_by": "alice",
      "created_at": "2026-03-30T10:15:00+08:00",
      "updated_at": "2026-03-30T10:20:00+08:00",
      "status": 1,
      "team_name": "data-platform"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 10,
    "total": 1,
    "total_page": 1
  }
}
```

### 说明

- 当 `page < 1` 时，后端按 `1` 处理
- 当 `page_size < 1` 或 `page_size > 100` 时，后端按 `10` 处理
- 当 `status` 存在且可解析为整数时，按状态过滤
- 当 `X-Current-Team` 存在时，只返回当前团队下的作业
- 当 `X-Current-Team` 不存在时，返回全部作业

## 创建作业

### 接口

`POST /v1/api/jobs`

### 请求头

| 请求头 | 必填 | 说明 |
| --- | --- | --- |
| `Authorization` | 是 | JWT Token |
| `Content-Type` | 是 | `application/json` |
| `X-Current-Team` | 否 | 当前团队上下文 |

### 请求体

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `title` | string | 否 | 作业标题 |
| `content` | string | 是 | 作业配置内容 |

### 请求示例

```bash
curl -X POST "http://localhost:10030/v1/api/jobs" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Current-Team: data-platform" \
  -d '{
    "title": "用户情感分析作业",
    "content": "source:\n  type: postgres\n  ip: 10.0.0.1\n  port: 5432\n  username: demo\n  password: demo\nsink:\n  type: doris\n  ip: 10.0.0.2\n  port: 9030\n  username: demo\n  password: demo\ntransforms:\n  - source_table: public.users\n    sink_table: ads.users\n    projection: \"id, name, sentiment_score(text) as sentiment\"\n    incremental_field: id\nworkflow_functions:\n  - name: sentiment_score\n    platform: dify\n    appid: app-demo\""
  }'
```

### 成功响应示例

```json
{
  "message": "作业创建成功",
  "data": {
    "id": 12,
    "title": "用户情感分析作业",
    "content": "source:\n  type: postgres\n  ...",
    "created_by": "alice",
    "created_at": "2026-03-30T10:15:00+08:00",
    "updated_at": "2026-03-30T10:15:00+08:00",
    "status": 0,
    "team_name": "data-platform"
  }
}
```

### 校验失败示例

```json
{
  "error": "作业配置验证失败",
  "details": [
    "source 不能为空",
    "至少需要一个 transform"
  ]
}
```

### 说明

- 创建时会自动写入创建人信息
- 创建时会继承当前请求的团队上下文
- 新创建的作业默认状态为 `0`
- `content` 会先经过配置校验

## 更新作业

### 接口

`PUT /v1/api/jobs/:id`

### 路径参数

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `id` | integer | 是 | 作业 ID |

### 请求头

| 请求头 | 必填 | 说明 |
| --- | --- | --- |
| `Authorization` | 是 | JWT Token |
| `Content-Type` | 是 | `application/json` |
| `X-Current-Team` | 否 | 当前团队上下文 |

### 请求体

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `title` | string | 否 | 作业标题 |
| `content` | string | 是 | 作业配置内容 |

### 请求示例

```bash
curl -X PUT "http://localhost:10030/v1/api/jobs/12" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Current-Team: data-platform" \
  -d '{
    "title": "用户情感分析作业-更新版",
    "content": "source:\n  type: postgres\n  ip: 10.0.0.1\n  ...\ntransforms:\n  - source_table: public.users\n    sink_table: ads.users\n    projection: \"id, name, sentiment_score(text) as sentiment\"\n    filter: \"id > 1000\"\n    incremental_field: id"
  }'
```

### 成功响应示例

```json
{
  "message": "作业更新成功",
  "data": {
    "id": 12,
    "title": "用户情感分析作业-更新版",
    "content": "source:\n  type: postgres\n  ...",
    "created_by": "alice",
    "created_at": "2026-03-30T10:15:00+08:00",
    "updated_at": "2026-03-30T11:00:00+08:00",
    "status": 0,
    "team_name": "data-platform"
  }
}
```

### 常见失败响应

运行中作业不可更新：

```json
{
  "error": "作业正在运行，无法修改"
}
```

跨团队无权限：

```json
{
  "error": "无权限修改其他团队的作业"
}
```

### 说明

- 更新前会检查作业是否存在
- 更新前会进行团队权限校验
- 运行中的作业不能更新内容
- `content` 更新前会再次经过配置校验

## 删除单个作业

### 接口

`DELETE /v1/api/jobs/:id`

### 路径参数

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `id` | integer | 是 | 作业 ID |

### 请求示例

```bash
curl -X DELETE "http://localhost:10030/v1/api/jobs/12" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "X-Current-Team: data-platform"
```

### 成功响应示例

```json
{
  "message": "作业删除成功"
}
```

### 常见失败响应

```json
{
  "error": "无权限删除其他团队的作业"
}
```

### 说明

- 删除前会校验作业是否存在
- 删除前会进行团队权限校验

## 批量删除作业

### 接口

`POST /v1/api/jobs/batch-delete`

### 请求头

| 请求头 | 必填 | 说明 |
| --- | --- | --- |
| `Authorization` | 是 | JWT Token |
| `Content-Type` | 是 | `application/json` |
| `X-Current-Team` | 否 | 当前团队上下文 |

### 请求体

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `ids` | integer[] | 是 | 待删除的作业 ID 列表 |

### 请求示例

```bash
curl -X POST "http://localhost:10030/v1/api/jobs/batch-delete" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Current-Team: data-platform" \
  -d '{
    "ids": [12, 13, 14]
  }'
```

### 完全成功响应示例

```json
{
  "message": "批量删除成功",
  "success_count": 3
}
```

### 部分成功响应示例

```json
{
  "message": "部分作业删除成功",
  "success_count": 2,
  "failed_count": 1,
  "failed_jobs": [
    {
      "id": 14,
      "reason": "作业正在运行，无法删除"
    }
  ]
}
```

### 常见失败响应

请求体为空数组：

```json
{
  "error": "作业ID列表不能为空"
}
```

团队校验失败：

```json
{
  "error": "无权限删除其他团队的作业(ID: 14)"
}
```

### 说明

- `ids` 不能为空数组
- 当请求带有团队上下文时，会逐个校验每个作业是否有权限删除
- 如果任意一个 ID 不存在，接口会直接返回错误
- 该接口存在“部分成功”语义，调用方应同时处理成功数和失败列表
