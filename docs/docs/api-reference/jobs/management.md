# Jobs Management API

## Introduction

This document covers create, read, update, delete, and batch delete operations for jobs.

Included endpoints:

- `GET /v1/api/jobs`
- `POST /v1/api/jobs`
- `PUT /v1/api/jobs/:id`
- `DELETE /v1/api/jobs/:id`
- `POST /v1/api/jobs/batch-delete`

Shared conventions:

- [Jobs API Overview](./overview.md)

## Get Job List

### Endpoint

`GET /v1/api/jobs`

### Query Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `page` | integer | No | Page number, default `1` |
| `page_size` | integer | No | Page size, default `10`, max `100` |
| `status` | integer | No | Filter by status, supports `0` or `1` |

### Headers

| Header | Required | Description |
| --- | --- | --- |
| `Authorization` | Yes | JWT token |
| `X-Current-Team` | No | Current team context |

### Example Request

```bash
curl "http://localhost:10030/v1/api/jobs?page=1&page_size=10&status=1" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "X-Current-Team: data-platform"
```

### Example Success Response

```json
{
  "data": [
    {
      "id": 12,
      "title": "User Sentiment Analysis Job",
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

### Notes

- When `page < 1`, the backend treats it as `1`
- When `page_size < 1` or `page_size > 100`, the backend uses `10`
- When `status` exists and can be parsed as an integer, the backend filters by status
- When `X-Current-Team` exists, only jobs from that team are returned
- When `X-Current-Team` does not exist, all jobs are returned

## Create Job

### Endpoint

`POST /v1/api/jobs`

### Headers

| Header | Required | Description |
| --- | --- | --- |
| `Authorization` | Yes | JWT token |
| `Content-Type` | Yes | `application/json` |
| `X-Current-Team` | No | Current team context |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `title` | string | No | Job title |
| `content` | string | Yes | Job configuration content |

### Example Request

```bash
curl -X POST "http://localhost:10030/v1/api/jobs" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Current-Team: data-platform" \
  -d '{
    "title": "User Sentiment Analysis Job",
    "content": "source:\n  type: postgres\n  ip: 10.0.0.1\n  port: 5432\n  username: demo\n  password: demo\nsink:\n  type: doris\n  ip: 10.0.0.2\n  port: 9030\n  username: demo\n  password: demo\ntransforms:\n  - source_table: public.users\n    sink_table: ads.users\n    projection: \"id, name, sentiment_score(text) as sentiment\"\n    incremental_field: id\nworkflow_functions:\n  - name: sentiment_score\n    platform: dify\n    appid: app-demo\""
  }'
```

### Example Success Response

```json
{
  "message": "Job created successfully",
  "data": {
    "id": 12
  }
}
```

### Notes

- The backend validates `content`
- When `X-Current-Team` is present, the created job is bound to that team

## Update Job

### Endpoint

`PUT /v1/api/jobs/:id`

### Path Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer | Yes | Job ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `title` | string | No | New job title |
| `content` | string | Yes | Updated job configuration |

### Notes

- The job must exist
- Team permission is checked if `X-Current-Team` is provided
- A running job cannot update `content`
- The backend validates the updated `content`

## Delete Single Job

### Endpoint

`DELETE /v1/api/jobs/:id`

### Notes

- The job must exist
- Team permission is checked if `X-Current-Team` is provided

## Batch Delete Jobs

### Endpoint

`POST /v1/api/jobs/batch-delete`

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `ids` | integer[] | Yes | List of job IDs to delete |

### Example Success Response

```json
{
  "success_count": 2,
  "failed_count": 1,
  "failed_jobs": [
    {
      "id": 3,
      "error": "No permission to delete jobs from another team"
    }
  ]
}
```

### Notes

- Batch delete may partially succeed
- `failed_jobs` records per-job failure details
