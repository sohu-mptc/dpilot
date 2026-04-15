# Jobs Progress API

## Introduction

This document describes APIs for querying job execution progress.

Included endpoints:

- `GET /v1/api/jobs/:jobId/progress`
- `GET /v1/api/jobs/:jobId/progress-list`

## Progress Data Model

An execution progress object contains:

| Field | Type | Description |
| --- | --- | --- |
| `id` | integer | Progress record ID |
| `job_id` | integer | Job ID |
| `projection_id` | integer | Projection ID, usually corresponding to a transform or projection shard |
| `total_rows` | integer | Total rows |
| `pending_rows` | integer | Pending rows |
| `loading_rows` | integer | Loading rows |
| `processing_rows` | integer | Processing rows |
| `completed_rows` | integer | Completed rows |
| `success_rows` | integer | Successful rows |
| `failed_rows` | integer | Failed rows |
| `created_at` | string | Creation time |
| `updated_at` | string | Update time |

Example:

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

## Get Progress for a Specific Projection

### Endpoint

`GET /v1/api/jobs/:jobId/progress`

### Path Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `jobId` | integer | Yes | Job ID |

### Query Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `projectionId` | integer | No | Projection ID, default `0` |

### Example Request

```bash
curl "http://localhost:10030/v1/api/jobs/12/progress?projectionId=0" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "X-Current-Team: data-platform"
```

### Example Success Response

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

### Example Empty Result

```json
{
  "data": null
}
```

### Notes

- If `projectionId` is omitted, the backend uses `0`
- If no progress exists, the API returns `data: null`
- The backend validates that the job exists before querying
- Team permission checks are performed when needed

## Get Progress for All Projections of a Job

### Endpoint

`GET /v1/api/jobs/:jobId/progress-list`

### Path Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `jobId` | integer | Yes | Job ID |

### Example Request

```bash
curl "http://localhost:10030/v1/api/jobs/12/progress-list" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "X-Current-Team: data-platform"
```

### Example Success Response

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
    }
  ]
}
```

### Notes

- The API returns all available projection progress records for the target job
- If no progress exists yet, the returned list may be empty
- The backend validates existence and team permissions before returning data
