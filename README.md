# DPILOT

DPILOT is an AI data processing platform designed for production scenarios with high concurrency and high throughput.

Chinese version: [`README_CN.md`](README_CN.md)

It uses a single `job.yaml` to define `source`, `transforms`, and `sink`, bringing data ingestion, field processing, filtering, AI workflow invocation, and result persistence into one production pipeline.

- Get started: [`docs/docs/guide/getting-started.md`](docs/docs/guide/getting-started.md)
- View example: [`docs/docs/guide/quick-example.md`](docs/docs/guide/quick-example.md)
- GitHub: `https://github.com/sohu-mptc/dpilot`

## Core Capabilities

- Unified data pipeline: define `source`, `transforms`, and `sink` in one `job.yaml`
- Workflow as Function: wrap Dify, DPilot, and N8N workflows as functions callable in `projection`
- Batch and incremental execution: support both historical large-table processing and continuous incremental jobs
- Visual job operations: create, start, stop, and monitor jobs in the Web Portal
- Platform configuration and governance: manage Dify, DPilot, and N8N connections centrally
- Team isolation: support unified governance for users, teams, platform settings, and job visibility

## What Is DPILOT

DPILOT is an AI data processing platform for team use. It combines data synchronization, field processing, AI workflow invocation, job runtime management, and team governance into one production pipeline, while being built for high-concurrency and high-throughput workloads.

Its positioning is:

- Its core value is to bring AI workflows into production-grade data pipelines in a stable way
- It solves the fragmentation between data sync, AI invocation, runtime management, and team governance
- It focuses not only on orchestration, but also on stable and controllable execution in production
- It is suitable for team-scale, production-oriented workloads rather than one-off scripts
- The project already provides a practical platform shape that is configurable, runnable, traceable, and governable

## Positioning

DPILOT is a data processing platform for high-concurrency, high-throughput production scenarios. Through Workflow as Function, it unifies AI workflows and large-scale data processing into a usable and stable production path.

### Good Fits

It is a good fit for tasks such as:

- Reading data continuously or in batches from databases and Kafka
- Performing field mapping, filtering, and complex field processing during data handling
- Integrating Dify and N8N workflows into formal data pipelines
- Managing jobs, platform settings, and collaboration boundaries through the Web console

### Problems It Solves

Teams moving from experiments to production often face several issues at once:

- Cross-database synchronization, field transformation, and filtering logic are scattered across SQL, scripts, and temporary jobs
- AI workflows already exist in Dify or N8N, but are difficult to connect reliably to batch data pipelines
- Large-table processing, incremental jobs, and long-running jobs often lack clear execution mechanisms and visible progress
- When multiple teams share one platform, job isolation, account management, and platform configuration governance can become difficult to control

The value of DPILOT is to bring these previously separate concerns back into one unified job model and one management entry point.

## How It Works

The runtime model of DPILOT can be summarized in three steps:

1. Read data from `source`
2. Perform field mapping, filtering, and workflow function calls in `transforms`
3. Write the processed result into `sink`

In this model:

- `job.yaml` is the unit that describes a job
- `projection` is the processing core responsible for field selection, overrides, and result generation
- `workflow_functions` registers external workflows as callable functions
- `platform` can be `dify`, `dpilot`, or `n8n`

The biggest differentiator of the project is Workflow as Function. DPILOT packages AI workflows into ordinary functions that can be called directly during data processing, allowing AI capabilities to enter formal production pipelines in a simpler and more stable way.

This means external workflows no longer remain isolated systems. They can be called directly in data processing like SQL-style functions. For example, when synchronizing comment data, you can run sentiment analysis, classification, moderation, or summarization on the `content` field and write the result back to the target table.

### `job.yaml` Example

```yaml
source:
  type: mysql
  ip: 10.23.192.124
  port: 3307
  username: dpilot
  password: dpilot123

sink:
  type: postgres
  ip: 10.23.192.124
  port: 5433
  username: dpilot
  password: dpilot123

transforms:
  - source_table: users.scores
    sink_table: users.scores
    projection: "*, analyze_score(score) as score_analysis"
    incremental_field: id
    incremental_order: ASC

workflow_functions:
  - name: analyze_score
    platform: dify
    appid: your-dify-appid
```

This configuration means reading `users.scores` from MySQL, calling `analyze_score(score)` during synchronization, and writing the result to PostgreSQL.

### `workflow_functions` Example

```yaml
# Use the Dify engine to execute a workflow on the Dify platform.
- name: math_add
  platform: dify
  appid: 303025cc-a1d1-4f13-a38e-41876d85fb21

# Use the built-in DPILOT engine to execute a Dify workflow.
- name: math_add
  platform: dpilot
  appid: 303025cc-a1d1-4f13-a38e-41876d85fb21

# Use the N8N engine to execute an N8N workflow.
- name: math_add
  platform: n8n
  appid: /webhook/24920f3c-7304-4d48-bdbf-5816db5e3904
```

### `transform` Example

```yaml
transforms:
  - source_table: users.scores_demo1
    sink_table: users.scores_demo1
    projection: "*, math_add(score) as score"
    incremental_field: id
    incremental_order: ASC

  - source_table: users.scores_demo2
    sink_table: users.scores_demo2
    projection: "name, score, math_add(score) as score"
    incremental_field: id
    incremental_order: ASC
```

## Why It Matters

### Let AI Run Reliably in Production Data Pipelines

Many teams do not lack AI workflows. What they lack is a way to make those workflows truly part of production data pipelines while still fitting high-concurrency and high-throughput processing. DPILOT addresses that by turning AI workflows into ordinary callable functions.

### Use One Job Model to Replace Scattered Processing Logic

DPILOT uses a single `job.yaml` to describe data sources, destinations, transformation rules, and workflow functions, bringing together logic that would otherwise be scattered across SQL, scripts, and service calls. That makes jobs easier to configure, reuse, maintain, and govern.

### Provide Production-Grade Runtime Control

DPILOT is not a temporary tool that merely "can run". It is built for formal production workloads, with clear separation between job configuration and job startup, plus support for incremental processing, batch execution, concurrency control, and runtime tracking.

### Support Team Collaboration and Platform Governance

DPILOT provides user management, team management, platform configuration management, and job isolation. That allows teams to move from individual experimentation to long-term shared platform usage with clearer collaboration boundaries and governance.

## Typical Scenarios

- Cross-database sync and structured processing: [`docs/docs/user-manual/cases/data-sync.md`](docs/docs/user-manual/cases/data-sync.md)
- AI-enhanced content processing: [`docs/docs/user-manual/cases/ai-enhanced-processing.md`](docs/docs/user-manual/cases/ai-enhanced-processing.md)
- Batch and incremental jobs: [`docs/docs/user-manual/cases/batch-and-incremental-jobs.md`](docs/docs/user-manual/cases/batch-and-incremental-jobs.md)
- Team collaboration and platform governance: [`docs/docs/user-manual/cases/team-collaboration-governance.md`](docs/docs/user-manual/cases/team-collaboration-governance.md)

## Quick Start

If you want to get the system running first, Docker Compose is the recommended path:

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
cp .env.example .env
docker compose -f docker/docker-compose.yaml up -d --build
```

After startup, you can access:

- Web Portal: `http://localhost:3000`
- API: `http://localhost:10030`
- Default account: `admin / admin123`

For complete installation methods, service deployment, and source-based startup, see:

- [`docs/docs/guide/getting-started.md`](docs/docs/guide/getting-started.md)
- [`docs/docs/user-manual/installation.md`](docs/docs/user-manual/installation.md)

## Where To Go Next

The homepage only answers three questions: what it is, what problems it solves, and where to start. To use DPILOT effectively, you should continue into the rest of the documentation.

If your goal is:

- To deploy and try it first: see [`docs/docs/guide/getting-started.md`](docs/docs/guide/getting-started.md)
- To understand project positioning and core concepts: see [`docs/docs/guide/what-is-dpilot.md`](docs/docs/guide/what-is-dpilot.md) and [`docs/docs/guide/core-concepts.md`](docs/docs/guide/core-concepts.md)
- To run your first job: see [`docs/docs/guide/quick-example.md`](docs/docs/guide/quick-example.md)
- To write and validate job configurations: see [`docs/docs/user-manual/features/job-structure.md`](docs/docs/user-manual/features/job-structure.md)
- To understand batch, incremental, and concurrency mechanisms: see [`docs/docs/user-manual/features/job-running-principles.md`](docs/docs/user-manual/features/job-running-principles.md)
- To configure Dify, DPILOT, and N8N connections: see [`docs/docs/user-manual/features/platform-config.md`](docs/docs/user-manual/features/platform-config.md)
- To manage jobs and inspect progress via APIs: see [`docs/docs/api-reference/jobs/overview.md`](docs/docs/api-reference/jobs/overview.md)

## Next Steps

- Deploy a runnable environment from [`docs/docs/guide/getting-started.md`](docs/docs/guide/getting-started.md)
- Run your first job from [`docs/docs/guide/quick-example.md`](docs/docs/guide/quick-example.md)
- Learn more about jobs, platform configuration, and team governance from [`docs/docs/user-manual/introduction.md`](docs/docs/user-manual/introduction.md)
- Integrate job management and progress query APIs from [`docs/docs/api-reference/jobs/overview.md`](docs/docs/api-reference/jobs/overview.md)
