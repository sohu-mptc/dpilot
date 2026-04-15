# Core Concepts

If you have finished deployment or already run the first example, the next thing worth understanding is DPILOT's core concepts.

These concepts answer several lower-level questions:

- Why can DPILOT both call Dify or N8N and still have its own execution engine?
- Why can a workflow be called like a function inside a job?
- What exactly does a `job.yaml` describe?
- How is one row processed from source table to destination table?

Taken together, these concepts explain DPILOT's core positioning: for high-concurrency, high-throughput production workloads, it unifies large-scale data processing and AI workflow integration into one production pipeline.

Suggested reading order:

1. [Workflow Engine](./core-concepts/workflow-engine.md)
2. [Workflow Functions](./core-concepts/workflow-functions.md)
3. [Job](./core-concepts/job.md)
4. [Data Flow](./core-concepts/data-flow.md)

## What Each Concept Explains

### Workflow Engine

Explains the relationship between Dify, DPILOT, and N8N as execution platforms, and why DPILOT includes its own execution engine for production workloads.

### Workflow Functions

Explains Workflow as Function: why workflows can be called like UDFs inside `projection` and become part of the data processing pipeline.

### Job

Explains the basic structure of `job.yaml`, including `source`, `sink`, `transforms`, and `workflow_functions`.

### Data Flow

Explains how data is read from the source, processed in `projection`, and written into the destination, and where AI workflows participate in that process.

## After Reading This Section

You should be able to answer:

- When to use `dify`, `dpilot`, or `n8n`
- Why `projection` is the core of job configuration
- What role `job.yaml` plays in DPILOT
- Why DPILOT looks like both data synchronization and an orchestrated processing pipeline
- Why it is better suited to production workloads than one-off scripts

## Next Step

- If the system is not deployed yet: [Installation](./getting-started.md)
- If you have not run the first example: [Quick Example](./quick-example.md)
- If you are ready to write jobs: [Job Configuration File](../user-manual/features/job-structure.md)
