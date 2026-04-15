# What Is DPILOT

DPILOT is an **AI data processing platform** for team use, focused on high-concurrency and high-throughput production workloads.

At its core, it is a `source -> transforms -> sink` processing engine. On top of that, DPILOT introduces Workflow as Function, packaging Dify, DPilot, and N8N workflows as functions that can be called directly inside jobs. That brings data sync, field processing, AI workflow invocation, job runtime management, and team governance into one production path.

It is not just a traditional ETL replacement. DPILOT fits tasks where you need to process batch or streaming-like data from databases or Kafka and also want a simple, stable way to connect AI workflows to production execution.

## Core Model

The runtime model has three steps:

1. Read data from `source`
2. Perform field mapping, filtering, and workflow function calls in `transforms`
3. Write the processed result into `sink`

In this model:

- `job.yaml` is the unit that describes a job
- `projection` is the processing core
- `workflow_functions` registers external workflows as functions callable in `projection`
- `platform` can be `dify`, `dpilot`, or `n8n`

## Workflow as Function

The key differentiator in DPILOT is turning workflows into functions that can be called directly during data processing.

That means you do not need an extra service layer to call AI platforms row by row. You can call workflows directly in `projection`, merge the return value into the current row, and let AI capabilities enter the production pipeline like ordinary functions.

For example:

```yaml
transforms:
  - source_table: users.comments
    sink_table: ads.comments
    projection: "id, content, sentiment_analyze(content) as sentiment"
    incremental_field: id

workflow_functions:
  - name: sentiment_analyze
    platform: dify
    appid: your-dify-appid
```

Current execution platforms:

- **Dify**: the Dify platform
- **DPilot**: DPILOT's built-in Dify workflow execution engine
- **N8N**: the N8N platform

## Why DPILOT Also Needs Its Own Engine

DPILOT does not only forward requests to external workflow platforms. It also includes its own execution engine.

That engine is designed specifically for executing Dify workflows in production. It is lighter and more focused than a workflow development platform, so it is better suited to high-concurrency, high-throughput data pipelines.

## Best Scenarios To Start With

- [Cross-Database Sync and Structured Processing](../user-manual/cases/data-sync.md)
- [AI-Enhanced Content Processing](../user-manual/cases/ai-enhanced-processing.md)
- [Batch and Incremental Jobs](../user-manual/cases/batch-and-incremental-jobs.md)
- [Team Collaboration and Platform Governance](../user-manual/cases/team-collaboration-governance.md)

If you want to understand the relationship between execution engines, jobs, and data flow in more depth, continue with:

- [Workflow Engine](./core-concepts/workflow-engine.md)
- [Workflow Functions](./core-concepts/workflow-functions.md)
- [Job](./core-concepts/job.md)
- [Data Flow](./core-concepts/data-flow.md)

## Next Step

- To run the system first: [Installation](./getting-started.md)
- To run a full example: [Quick Example](./quick-example.md)
- To go deeper: [User Manual](../user-manual/introduction.md)
