# Jobs Lifecycle API

## Introduction

This document describes the start and stop API for jobs.

Included endpoint:

- `POST /v1/api/jobs/:id/status`

## Update Job Status

### Endpoint

`POST /v1/api/jobs/:id/status`

### Path Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | integer | Yes | Job ID |

### Headers

| Header | Required | Description |
| --- | --- | --- |
| `Authorization` | Yes | JWT token |
| `Content-Type` | Yes | `application/json` |
| `X-Current-Team` | No | Current team context |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `status` | integer | Yes | Target status, only `0` or `1` |

### Status Values

| Value | Meaning |
| --- | --- |
| `0` | Stop job |
| `1` | Start job |

### Example: Start a Job

```bash
curl -X POST "http://localhost:10030/v1/api/jobs/12/status" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Current-Team: data-platform" \
  -d '{
    "status": 1
  }'
```

Success response:

```json
{
  "message": "Job status updated to running"
}
```

### Example: Stop a Job

```bash
curl -X POST "http://localhost:10030/v1/api/jobs/12/status" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Current-Team: data-platform" \
  -d '{
    "status": 0
  }'
```

Success response:

```json
{
  "message": "Job status updated to stopped"
}
```

### Common Failure Responses

Invalid status value:

```json
{
  "error": "Status must be 0 or 1"
}
```

No permission across teams:

```json
{
  "error": "No permission to modify the status of jobs from another team"
}
```

Invalid job ID:

```json
{
  "error": "Invalid job ID"
}
```

### Notes

- The backend validates that the job exists before updating status
- The backend performs team permission checks when needed
- The status value must be `0` or `1`
- This API only starts and stops jobs; it does not update job content

## Relationship to the Update API

- Job content updates are handled by [Jobs Management API](./management.md)
- Job start and stop are handled by this page
