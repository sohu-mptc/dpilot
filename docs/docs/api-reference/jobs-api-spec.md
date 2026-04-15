# Jobs API Reference Refactor Spec

## Document Goal

This document records the information architecture plan for the jobs-related API reference pages under `docs/api-reference/`.

The plan is based on the following code:

- Route entry: `server/pkg/core/httpserver/http_server.go`
- Handler logic: `server/pkg/core/httpserver/handlers/job_handler.go`
- Related models:
  - `server/pkg/core/storage/dpilotdb/pgmodels/job.go`
  - `server/pkg/core/models/job_execution_progress.go`

## Route Scope

The routes directly related to jobs in `http_server.go` currently include eight endpoints, all under the JWT-protected `/v1/api` route group:

- `GET /jobs`
- `POST /jobs`
- `PUT /jobs/:id`
- `DELETE /jobs/:id`
- `POST /jobs/:id/status`
- `POST /jobs/batch-delete`
- `GET /jobs/:jobId/progress`
- `GET /jobs/:jobId/progress-list`

## Design Conclusion

The jobs API documentation should be split into **four top-level pages**, instead of keeping everything inside a single `jobs.md`.

Reasons:

- The interfaces already separate naturally into resource management, runtime control, and execution progress
- Team isolation, authentication, and status enums are shared rules that belong in an overview page
- The structure will still scale if future interfaces add details, validation, retry, or logs

## Top-Level Structure

### 1. Overview and Shared Conventions

Suggested page:

- `jobs/overview.md`

Suggested content:

- API capability boundary
- Base path: `/v1/api`
- Auth: JWT
- Team context header: `X-Current-Team`
- Job resource model
- Status enum
- Shared behaviors
- Error response style

### 2. Job Management

Suggested page:

- `jobs/management.md`

Suggested content:

- Create, query, update, delete, and batch delete
- Request and response details
- Pagination and status filtering rules
- Validation behavior for the `content` field
- Partial success semantics for batch delete

Suggested internal order:

1. Get job list
2. Create job
3. Update job
4. Delete one job
5. Batch delete jobs

### 3. Job Lifecycle

Suggested page:

- `jobs/lifecycle.md`

Suggested content:

- Start and stop interfaces
- Status change request body
- Valid status values
- Permission and existence validation

### 4. Job Progress

Suggested page:

- `jobs/progress.md`

Suggested content:

- Progress model
- Query one projection's progress
- Query the full progress list for a job
- Empty results and permission validation
