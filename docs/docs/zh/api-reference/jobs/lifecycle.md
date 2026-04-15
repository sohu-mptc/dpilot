# 作业运行控制 API

## 简介

本文档介绍作业的启动与停止接口。

包含以下端点：

- `POST /v1/api/jobs/:id/status`

## 更新作业状态

### 接口

`POST /v1/api/jobs/:id/status`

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
| `status` | integer | 是 | 目标状态，仅支持 `0` 或 `1` |

### 状态值说明

| 状态值 | 含义 |
| --- | --- |
| `0` | 停止作业 |
| `1` | 启动作业 |

### 启动作业示例

```bash
curl -X POST "http://localhost:10030/v1/api/jobs/12/status" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Current-Team: data-platform" \
  -d '{
    "status": 1
  }'
```

成功响应：

```json
{
  "message": "作业状态已更新为运行"
}
```

### 停止作业示例

```bash
curl -X POST "http://localhost:10030/v1/api/jobs/12/status" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Current-Team: data-platform" \
  -d '{
    "status": 0
  }'
```

成功响应：

```json
{
  "message": "作业状态已更新为停止"
}
```

### 常见失败响应

状态值不合法：

```json
{
  "error": "状态必须为0或1"
}
```

跨团队无权限：

```json
{
  "error": "无权限修改其他团队的作业状态"
}
```

作业 ID 非法：

```json
{
  "error": "无效的作业ID"
}
```

### 说明

- 更新状态前会校验作业是否存在
- 更新状态前会进行团队权限校验
- 状态值必须为 `0` 或 `1`
- 当前接口只负责启停，不负责修改作业内容

## 与作业更新接口的关系

- 作业内容修改由 [作业管理](./management.md) 中的更新接口负责
- 作业启停由当前接口负责
- 运行中的作业不能通过更新接口直接修改内容

## 错误码

| 状态码 | 场景 |
| --- | --- |
| `400` | 作业 ID 非法、请求体错误、状态值非法 |
| `403` | 无权限修改其他团队的作业状态 |
| `404` | 作业不存在 |
| `500` | 更新状态失败 |
