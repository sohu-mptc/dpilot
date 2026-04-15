# Batch and Incremental Jobs

## Scenario Definition

This scenario is for long-running production tasks. Users care not only about how to define a job, but whether it can run reliably in batch or continuous incremental mode with clear boundaries, visible progress, and controlled system pressure.

It fits large historical tables, continuously growing datasets, and long-running production workloads. Some tasks need to keep processing new data, while others need to finish a large historical table in batches. Both require strong pagination behavior, execution strategy, and runtime visibility.

In these scenarios, syntax is not the main challenge. The hard part is the runtime mechanism: how to avoid reading too much data at once, how to choose the right execution mode based on source table characteristics, how to remain stable under high concurrency and throughput, and how to know exactly where the job currently is.

DPILOT includes a workflow execution engine designed for high-concurrency, high-throughput workloads. It can choose proper pagination and execution behavior based on source table characteristics and supports both stable batch execution and stable incremental execution.

## Typical Users

- Data engineering teams
- Platform operations teams
- Business engineering teams responsible for production jobs
- Teams that process large tables, incremental data, or long-running jobs

## Problems Users Need To Solve

- Large tables cannot be loaded in one pass and require pagination
- Some tasks fit continuous incremental execution while others fit one-time batch execution
- Once a job starts, users need to know current position, successes, and failures
- When multiple jobs run together, the system must control total concurrency pressure

## How DPILOT Solves It

- Jobs are started and stopped explicitly, so runtime boundaries are clear
- Scheduling is based on `transform`, and multiple jobs can run concurrently
- Use `incremental_field` for continuous incremental processing on source tables with a monotonic field
- Use `rownum_order_field` for large-table batch processing when the source lacks a monotonic field
- Use Job Tracking to inspect total progress, success count, failure count, and partition progress
- Use global and per-job concurrency limits to control pressure
- Use Workflow as Function so AI capabilities can participate directly in batch pipelines

## What This Scenario Overview Should Emphasize

- Users need not only to define jobs, but to run them stably for a long time
- `incremental_field` and `rownum_order_field` fit continuous incremental execution and one-time batch execution respectively
- Job start/stop, progress tracking, and concurrency control are the key capabilities
- The example should reflect production-style workloads such as continuous new data processing or large historical table processing in batches

## Typical Example

For example, continuously process new comments from Kafka, or run through a large historical article table in batches:

- When new data arrives continuously, DPILOT processes only the new records incrementally
- Or it creates a temporary table from a candidate key and processes the historical data in batches
- During execution it may call AI workflows for classification, review, sentiment analysis, or field enrichment
- Users can observe both overall and partition-level progress in the Portal
- Failed AI calls are recorded as failed rows and do not block other rows
