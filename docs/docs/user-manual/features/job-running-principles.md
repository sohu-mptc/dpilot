# Job Runtime Principles

This page explains how DPILOT executes jobs and why those mechanisms affect how you configure and use jobs.

## When This Page Is Useful

Read this page if you already know how to create jobs but still want to understand:

- Why a job does not run immediately after creation
- Why some tasks fit continuous incremental execution while others fit one-time batch execution
- Why large-table processing requires a pagination field or candidate ordering field
- How the platform controls overall pressure when multiple jobs run together

## Why Jobs Must Be Started Explicitly

- A job does not run immediately after it is created
- It enters the running state only after you explicitly start it
- After you stop it, the platform no longer continues processing it

This separation keeps configuration saving and actual execution as two different actions, so configuration can be validated first and execution can begin at the right time.

![job-management-2.png](job-management-2.png)

## How Jobs Are Executed

- DPILOT periodically loads newly started jobs and unloads stopped jobs
- The actual scheduling unit is `transform`, not the whole `job`
- Multiple jobs can run in parallel
- Multiple `transform` blocks inside the same `job` do not currently run in parallel

Typical execution flow:

1. Read the fields required by `projection` from `source_table`
2. Parse function calls inside `projection` and execute them according to `workflow_functions`
3. Merge original fields and function results, then write them into `sink_table`

## Two Core Processing Modes

Depending on whether the source table provides a suitable pagination field, DPILOT uses two patterns: `incremental_field` and `rownum_order_field`.

### `incremental_field`

Suitable when:

- One field can uniquely identify records
- That field is sortable
- The job should keep running and continuously process new data

DPILOT performs paginated queries based on that field, for example:

```sql
WHERE $incremental_field > $last_index
ORDER BY $incremental_field ASC
LIMIT 10
```

This mode is close to continuous incremental execution:

- If no new data exists, the job waits
- When new data arrives, processing continues
- It is suitable for long-running production workloads

### `rownum_order_field`

Suitable when:

- The source table does not have a proper monotonic field
- But it does have a stable ordering field or field combination
- The goal is closer to one-time batch processing of historical data

DPILOT generates a temporary table based on the ordering field and adds a monotonic `row_num`, then paginates against that generated field.

```sql
CREATE TABLE %s AS
    SELECT ROW_NUMBER() OVER (ORDER BY %s) AS %s, t.*
    FROM %s t
%s
```

This mode is better for batch execution:

- New rows inserted after the temporary table is created are not picked up automatically
- The target is to finish the current historical dataset
- The job is often stopped after one batch run completes

## How To Choose

### Prefer `incremental_field`

If the source table has a suitable monotonic field, use it first. It better matches real production incremental workloads and usually has more stable performance.

### Use `rownum_order_field` When Needed

If the source cannot support stable pagination directly, fall back to the temporary-table approach. It works, but the cost is usually higher and the pattern is more batch-oriented.

## Concurrency Control

DPILOT uses concurrency limits so jobs do not overload the source database, destination database, or workflow platform.

### Two Levels of Limits

| Limit Level | Config Item | Description |
| --- | --- | --- |
| Global total tasks | `MAX_CONCURRENT_TOTAL_TASKS` | Upper bound on the total number of tasks being processed across all jobs |
| Per-job tasks | `MAX_CONCURRENT_JOB_TASKS` | Upper bound on the number of tasks processed by a single job at the same time |

### Tuning Recommendations

- If the workflow platform performs well, you can increase `MAX_CONCURRENT_JOB_TASKS`
- If the external platform is the bottleneck, reduce per-job concurrency first
- For large deployments, tune global concurrency together with CPU, memory, and database capacity

## Log Locations

Log directories vary by deployment mode.

### `service` Mode

In the packaged deployment directory produced by `package.sh`, logs are usually located at:

- `./server/log`

### `docker-compose` Mode

Depending on the image and compose configuration:

- Log directory inside the container: `/app/log`
- Persisted through the Docker named volume `server_logs`

## Practical Recommendations

### Prefer Source Tables With Pagination-Friendly Fields

If the source has a stable monotonic field, DPILOT will be easier to use for pagination, incremental execution, and performance control.

### Do Not Use SQLite as the Formal Production Database

If no explicit database is configured, DPILOT can use SQLite by default. That is fine for trying features, but not for high concurrency or formal production use.

## FAQ

### Will Incremental Sync Reprocess Old Rows That Were Updated?

Usually not, if the update does not change `incremental_field`. In that case, replay behavior needs to be planned separately based on execution records and target data.

### If a Job Is Interrupted, Does It Start From Scratch?

Usually not. Completed parts keep their progress, and only unfinished work after the interruption needs to continue.

### Can Multiple Jobs Run at the Same Time?

Yes. DPILOT supports concurrent job execution, constrained by global and per-job concurrency limits.

### What Happens When a Function Call Times Out?

It is usually recorded as a failed row. Other rows continue to be processed instead of letting one failure block the entire job.

### Does Pagination Impact the Source Database?

Yes. The impact depends strongly on the pagination strategy. `incremental_field` is typically more index-friendly, while `rownum_order_field` is usually more expensive because it involves temporary tables.
