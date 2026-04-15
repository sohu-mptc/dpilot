# Jobs API Overview

## Introduction

This document describes the shared conventions, resource model, and common rules for jobs-related APIs in DPILOT.

Relevant backend implementation:

- `server/pkg/core/httpserver/http_server.go`
- `server/pkg/core/httpserver/handlers/job_handler.go`

Current endpoints:

- `GET /v1/api/jobs`
- `POST /v1/api/jobs`
- `PUT /v1/api/jobs/:id`
- `DELETE /v1/api/jobs/:id`
- `POST /v1/api/jobs/:id/status`
- `POST /v1/api/jobs/batch-delete`
- `GET /v1/api/jobs/:jobId/progress`
- `GET /v1/api/jobs/:jobId/progress-list`

## Basics

### Base Path

`/v1/api`

### Authentication

All jobs-related APIs are under JWT-protected routes. Requests must include:

```http
Authorization: Bearer <token>
```

Requests without a valid token are rejected by middleware.

### Team Context

Requests may include the current team context through:

```http
X-Current-Team: data-platform
```

When this header is present:

- Job lists are filtered by the current team
- Newly created jobs record the current team
- Update, delete, status change, and progress queries perform team permission checks

When the header is absent:

- List APIs return all jobs
- Newly created jobs may have an empty `team_name`

## Resource Model

### Job Object

Core fields returned by jobs APIs:

| Field | Type | Description |
| --- | --- | --- |
| `id` | integer | Job ID |
| `title` | string | Job title |
| `content` | string | Job configuration content, usually `job.yaml` text |
| `created_by` | string | Creator username |
| `created_at` | string | Creation time |
| `updated_at` | string | Update time |
| `status` | integer | Job status |
| `team_name` | string | Owning team |

Example:

```json
{
  "id": 12,
  "title": "User Sentiment Analysis Job",
  "content": "source:\n  type: postgres\n  ip: 10.0.0.1\n  ...",
  "created_by": "alice",
  "created_at": "2026-03-30T10:15:00+08:00",
  "updated_at": "2026-03-30T10:20:00+08:00",
  "status": 0,
  "team_name": "data-platform"
}
```

### Pagination Object

The `pagination` field in list responses has the following structure:

| Field | Type | Description |
| --- | --- | --- |
| `page` | integer | Current page |
| `page_size` | integer | Items per page |
| `total` | integer | Total records |
| `total_page` | integer | Total pages |

## Job Status

| Value | Meaning |
| --- | --- |
| `0` | Stopped |
| `1` | Running |

Notes:

- Newly created jobs default to `0`
- Status changes are done through `POST /jobs/:id/status`
- Running jobs cannot update `content`

## Shared Behavior Rules

### Configuration Validation

When creating or updating a job, the backend validates the `content` field.

On validation failure, the response contains:

- `error`
- `details`

Example:

```json
{
  "error": "Job configuration validation failed",
  "details": [
    "source.type must be mysql, postgres, or doris",
    "at least one transform is required"
  ]
}
```

See the structure of `content` here:

- [/en/user-manual/features/job-structure](../../user-manual/features/job-structure.md)

### Team Permission Constraints

When a request includes `X-Current-Team` and the target job belongs to another team, the API returns `403`.

Typical cases:

- Updating another team's job
- Deleting another team's job
- Updating another team's job status
- Reading another team's execution progress

### Runtime State Constraints

When a job is running, its content cannot be updated directly.

Typical error:

```json
{
  "error": "Job is running and cannot be modified"
}
```

## Response Style

### Success Responses

Successful responses may contain one or more of:

- `message`
- `data`
- `pagination`
- `success_count`
- `failed_count`
- `failed_jobs`

### Error Responses

Common error categories:

| Status Code | Description |
| --- | --- |
| `400` | Invalid parameters, invalid status value, or business validation failure |
| `403` | No permission to access a job from another team |
| `404` | Job does not exist |
| `500` | Server-side processing failure |

Examples:

```json
{
  "error": "Invalid job ID"
}
```

```json
{
  "error": "No permission to delete jobs from another team"
}
```

## Quick Links

- [Job Management](./management.md)
- [Job Lifecycle](./lifecycle.md)
- [Job Progress](./progress.md)
