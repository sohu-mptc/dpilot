---
layout: home
hero:
  name: DPILOT
  text: AI Data Processing Platform
  tagline: An AI data processing platform for production scenarios with high concurrency and high throughput.
  actions:
    - theme: brand
      text: Get Started
      link: /guide/getting-started
    - theme: alt
      text: View Example
      link: /guide/quick-example
    - theme: alt
      text: GitHub
      link: https://github.com/sohu-mptc/dpilot
features:
  - title: Unified Data Pipeline
    details: Use one `job.yaml` to define `source`, `transforms`, and `sink`, so data ingestion, field processing, filtering, and persistence stay in one job definition.
  - title: Workflow as Function
    details: Wrap Dify, DPilot, and N8N workflows as functions callable directly in `projection`, so AI capabilities enter production pipelines like ordinary functions.
  - title: Batch and Incremental Execution
    details: Use `incremental_field` and `rownum_order_field` to support long-running incremental jobs and large historical table processing under high throughput.
  - title: Visual Job Operations
    details: Create, start, stop, and monitor jobs in the Web Portal, with overall progress, partition progress, success counts, and failure counts.
  - title: Platform Configuration and Governance
    details: Maintain Dify, DPilot, and N8N connection settings centrally instead of repeating platform access details in every job.
  - title: Team Isolation
    details: Isolate job visibility by team context and manage users, teams, and platform settings centrally for shared team use.
---

## What Is DPILOT

DPILOT is an AI data processing platform built for team use. It combines data synchronization, field processing, AI workflow invocation, job runtime management, and team governance in one production pipeline, and is designed for high-concurrency, high-throughput workloads.

- Its core value is to bring AI workflows into production-grade data pipelines in a stable way.
- It solves the fragmentation between data sync, AI invocation, runtime management, and team governance.
- It focuses not only on orchestration, but also on stable and controllable execution in production.
- It is better suited to team-scale, long-running production tasks than one-off scripts.
- The project already provides a practical platform shape: configurable, runnable, traceable, and governable.

## Positioning

DPILOT is a data processing platform for high-concurrency, high-throughput production scenarios. With Workflow as Function, it brings AI workflows and large-scale data processing into the same usable and stable production path.

### Good Fits

It fits tasks such as:

- Reading data continuously or in batches from databases and Kafka
- Performing field mapping, filtering, and complex field processing during data handling
- Integrating Dify or N8N workflows into formal data pipelines
- Managing jobs, platform settings, and collaboration boundaries through the Web console

### Problems It Solves

Teams moving from experiments to production often hit the same issues:

- Cross-database sync, field transformation, and filtering logic are scattered across SQL, scripts, and temporary jobs
- AI workflows already exist in Dify or N8N, but are hard to connect reliably to batch data pipelines
- Large-table processing, incremental jobs, and long-running jobs lack clear execution mechanisms and visible progress
- When multiple teams share one platform, job isolation, account management, and platform configuration governance become hard to control

DPILOT brings these separate concerns back into one unified job model and one management entry point.

## How It Works

The runtime model has three steps:

1. Read data from `source`
2. Perform field mapping, filtering, and workflow function calls in `transforms`
3. Write the processed result into `sink`

In that model:

- `job.yaml` is the unit that describes a job
- `projection` is the processing core
- `workflow_functions` registers external workflows as callable functions
- `platform` can be `dify`, `dpilot`, or `n8n`

The biggest differentiator is Workflow as Function. DPILOT packages AI workflows into ordinary functions that can be called directly during data processing, making AI easier to use in formal production pipelines.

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

This configuration means: read `users.scores` from MySQL, call `analyze_score(score)` during synchronization, and write the result to PostgreSQL.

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

### Let AI Run Reliably Inside Production Data Pipelines

Many teams do not lack AI workflows. What they lack is a production-ready way to connect those workflows to high-concurrency, high-throughput data pipelines. DPILOT solves that by making AI workflows callable like ordinary functions.

### Use One Job Model Instead of Scattered Logic

DPILOT uses one `job.yaml` to describe data sources, destinations, transform rules, and workflow functions. That replaces scattered SQL, scripts, and API calls with one reusable job model.

### Provide Production-Grade Control

DPILOT is not a temporary tool that merely "can run". It separates job configuration from job start, supports incremental execution, batch execution, concurrency control, and runtime tracking.

### Support Team Collaboration and Governance

DPILOT includes user management, team management, platform configuration, and job isolation. That makes it suitable for long-term use on shared team platforms.

## Typical Scenarios

- [Cross-Database Sync and Structured Processing](./user-manual/cases/data-sync.md)
- [AI-Enhanced Content Processing](./user-manual/cases/ai-enhanced-processing.md)
- [Batch and Incremental Jobs](./user-manual/cases/batch-and-incremental-jobs.md)
- [Team Collaboration and Platform Governance](./user-manual/cases/team-collaboration-governance.md)

## Quick Start

If you want to get the system running first, Docker Compose is the shortest path:

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
cp .env.example .env
docker build -f docker/server/Dockerfile -t dpilot-server:latest .
docker build -f docker/web/Dockerfile -t dpilot-web:latest .
docker compose -f docker/docker-compose.yaml up -d
```

After startup:

- Web Portal: `http://localhost:3000`
- API: `http://localhost:10030`
- Default account: `admin / admin123`

For more complete installation methods:

- [Guide / Installation](./guide/getting-started.md)
- [User Manual / Installation](./user-manual/installation.md)

## Where To Go Next

- Deploy an environment from [Get Started](./guide/getting-started.md)
- Run your first job from [Quick Example](./guide/quick-example.md)
- Learn jobs, platform settings, and governance from the [User Manual](./user-manual/introduction.md)
- Integrate job management APIs from the [API Reference](./api-reference/jobs/overview.md)
