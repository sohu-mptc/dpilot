# Job Management

This page explains how to create, start, stop, and track jobs in the DPILOT console.

## What This Page Solves

Once platform configuration, workflow functions, and `job.yaml` are ready, the final question is how to put the job into the console, actually run it, and keep observing its execution state.

DPILOT currently uses two pages for this:

- **Job Management**: create, edit, start, stop, and delete jobs
- **Job Tracking**: inspect runtime progress in real time

## Recommended Prerequisites

- [Platform Configuration](./platform-config.md) has been completed
- [Job Configuration File](./job-structure.md) is ready

## What You Can Do on the Job Management Page

### Create and Edit Jobs

The Job Management page is used to maintain job titles and configuration content.

Common actions:

- Create a job
- Edit job configuration
- View the existing job list
- Delete a single job
- Batch delete jobs

![job-management-1.png](job-management-1.png)

### Start and Stop Jobs

A job does not execute immediately after it is created. DPILOT starts processing only after you explicitly click Start and the job enters the running state.

That means:

- Creating a job only saves the configuration
- Starting a job begins real execution
- Stopping a job prevents subsequent processing

![job-management-2.png](job-management-2.png)

## What You Can Do on the Job Tracking Page

The Job Tracking page is for observing execution, not editing configuration.

### View Progress

1. Open Job Tracking
2. Select the target job
3. Inspect summary metrics, overall progress, and partition progress

The page usually shows:

- Total rows
- Pending rows
- Completed rows
- Success rows
- Failed rows
- Detailed partition-level status

### Auto Refresh

To monitor running jobs more easily, the page supports:

- Manual refresh
- Auto refresh at 1 / 2 / 5 / 10 second intervals

## Job Status

| Status | Description |
| --- | --- |
| Running | The job has been started and is executing or waiting for scheduling |
| Stopped | The job is no longer executing |

## Progress Status Notes

- Running normally: the progress bar shows a normal running state
- Fully completed: the progress bar shows completion
- Partial failure: when failed rows exist, the page highlights an abnormal state

## When To Read Job Runtime Principles

Continue with [Job Runtime Principles](./job-running-principles.md) if you care about:

- Why jobs must be started manually
- Why some jobs fit continuous execution while others fit batch execution
- The difference between `incremental_field` and `rownum_order_field`
- How concurrency and pagination affect runtime behavior

## Manage Jobs via API

### Get Job List

```bash
curl "http://localhost:10030/api/v1/jobs?page=1&page_size=10&status=1" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### Create Job

```bash
curl -X POST http://localhost:10030/api/v1/jobs \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Sentiment Analysis Job",
    "content": "source:\n  type: postgres\n  ip: 10.23.192.124\n  ..."
  }'
```

### Update Job

```bash
curl -X PUT http://localhost:10030/api/v1/jobs/{id} \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "New Title",
    "content": "new config content"
  }'
```

### Update Job Status

```bash
# Start: status=1, Stop: status=0
curl -X PUT http://localhost:10030/api/v1/jobs/{id}/status \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": 1}'
```

### Delete Job

```bash
curl -X DELETE http://localhost:10030/api/v1/jobs/{id} \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### Batch Delete Jobs

```bash
curl -X POST http://localhost:10030/api/v1/jobs/batch-delete \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"ids": [1, 2, 3]}'
```

### Get Job Progress

```bash
curl http://localhost:10030/api/v1/jobs/{id}/progress \
  -H "Authorization: Bearer YOUR_TOKEN"
```
