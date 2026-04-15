# 作业执行进度 API

## 简介

本文档介绍作业执行进度查询接口。

包含以下端点：

- `GET /v1/api/jobs/:jobId/progress`
- `GET /v1/api/jobs/:jobId/progress-list`

## 进度数据模型

执行进度对象包含以下字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | integer | 进度记录 ID |
| `job_id` | integer | 作业 ID |
| `projection_id` | integer | projection ID，一般对应某个 transform 或投影分片 |
| `total_rows` | integer | 总行数 |
| `pending_rows` | integer | 待处理行数 |
| `loading_rows` | integer | 加载中行数 |
| `processing_rows` | integer | 处理中行数 |
| `completed_rows` | integer | 已完成行数 |
| `success_rows` | integer | 成功行数 |
| `failed_rows` | integer | 失败行数 |
| `created_at` | string | 创建时间 |
| `updated_at` | string | 更新时间 |

示例：

```json
{
  "id": 31,
  "job_id": 12,
  "projection_id": 0,
  "total_rows": 10000,
  "pending_rows": 1000,
  "loading_rows": 0,
  "processing_rows": 200,
  "completed_rows": 9000,
  "success_rows": 8950,
  "failed_rows": 50,
  "created_at": "2026-03-30T10:16:00+08:00",
  "updated_at": "2026-03-30T10:25:30+08:00"
}
```

## 获取指定 projection 的执行进度

### 接口

`GET /v1/api/jobs/:jobId/progress`

### 路径参数

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `jobId` | integer | 是 | 作业 ID |

### 查询参数

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `projectionId` | integer | 否 | projection ID，默认 `0` |

### 请求示例

```bash
curl "http://localhost:10030/v1/api/jobs/12/progress?projectionId=0" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "X-Current-Team: data-platform"
```

### 成功响应示例

```json
{
  "data": {
    "id": 31,
    "job_id": 12,
    "projection_id": 0,
    "total_rows": 10000,
    "pending_rows": 1000,
    "loading_rows": 0,
    "processing_rows": 200,
    "completed_rows": 9000,
    "success_rows": 8950,
    "failed_rows": 50,
    "created_at": "2026-03-30T10:16:00+08:00",
    "updated_at": "2026-03-30T10:25:30+08:00"
  }
}
```

### 空结果示例

```json
{
  "data": null
}
```

### 说明

- 当未传 `projectionId` 时，后端按 `0` 处理
- 当目标进度不存在时，返回 `data: null`
- 查询前会校验作业是否存在
- 查询前会进行团队权限校验

## 获取作业全部 projection 的执行进度

### 接口

`GET /v1/api/jobs/:jobId/progress-list`

### 路径参数

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `jobId` | integer | 是 | 作业 ID |

### 请求示例

```bash
curl "http://localhost:10030/v1/api/jobs/12/progress-list" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "X-Current-Team: data-platform"
```

### 成功响应示例

```json
{
  "data": [
    {
      "id": 31,
      "job_id": 12,
      "projection_id": 0,
      "total_rows": 10000,
      "pending_rows": 1000,
      "loading_rows": 0,
      "processing_rows": 200,
      "completed_rows": 9000,
      "success_rows": 8950,
      "failed_rows": 50,
      "created_at": "2026-03-30T10:16:00+08:00",
      "updated_at": "2026-03-30T10:25:30+08:00"
    },
    {
      "id": 32,
      "job_id": 12,
      "projection_id": 1,
      "total_rows": 5000,
      "pending_rows": 0,
      "loading_rows": 0,
      "processing_rows": 0,
      "completed_rows": 5000,
      "success_rows": 5000,
      "failed_rows": 0,
      "created_at": "2026-03-30T10:16:00+08:00",
      "updated_at": "2026-03-30T10:24:00+08:00"
    }
  ]
}
```

### 空结果示例

```json
{
  "data": []
}
```

### 说明

- 无数据时返回空数组 `[]`
- 查询前会校验作业是否存在
- 查询前会进行团队权限校验

## 单个进度与进度列表的区别

| 接口 | 语义 | 空结果表现 |
| --- | --- | --- |
| `/jobs/:jobId/progress` | 查询单个 projection 的进度 | `data: null` |
| `/jobs/:jobId/progress-list` | 查询作业下所有 projection 的进度 | `data: []` |

## 进度字段解读

- `total_rows` 是该 projection 当前统计周期的总任务量
- `pending_rows` 是尚未开始处理的行数
- `loading_rows` 是处于装载阶段的行数
- `processing_rows` 是正在处理的行数
- `completed_rows` 是已经结束处理的总行数，通常等于成功数加失败数
- `success_rows` 是处理成功的行数
- `failed_rows` 是处理失败的行数

## 错误码

| 状态码 | 场景 |
| --- | --- |
| `400` | 作业 ID 非法 |
| `403` | 无权限查看其他团队的作业进度 |
| `404` | 作业不存在 |
| `500` | 获取进度失败 |
