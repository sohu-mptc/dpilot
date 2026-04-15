# Introduction

This manual focuses on one question: how to use DPILOT in practice.

If the home page answers "what DPILOT is", this section answers a different set of execution-oriented questions:

- How to deploy and configure the system
- Which scenarios fit DPILOT
- How to connect Dify, DPilot, and N8N
- How to write `job.yaml` so that large-scale data processing and AI workflows run in one pipeline
- How to manage users, teams, and job isolation in team environments

## How To Read This Section

The user manual is organized into four groups, from first use to production rollout.

### 1. Getting Started

- [Installation](./installation.md): get the system running
- [Configuration](./configuration.md): complete runtime settings

### 2. Understand By Task

- [Use Case Overview](./cases/overview.md): identify which task type matches your goal
- [Cross-Database Sync and Structured Processing](./cases/data-sync.md): start from the most basic cross-database synchronization
- [AI-Enhanced Processing](./cases/ai-enhanced-processing.md): understand how Workflow as Function brings AI workflows into data pipelines
- [Batch and Incremental Jobs](./cases/batch-and-incremental-jobs.md): understand continuous execution, large-table processing, and high-concurrency runtime behavior
- [Team Collaboration and Governance](./cases/team-collaboration-governance.md): understand multi-user collaboration and governance boundaries

### 3. Core Operations

- [Platform Configuration](./features/platform-config.md): connect Dify, DPilot, and N8N
- [Job Configuration File](./features/job-structure.md): write `job.yaml`
- [Job Management](./features/job-management.md): create, start, and track jobs in the console
- [Job Runtime Principles](./features/job-running-principles.md): understand incremental execution, batch execution, and concurrency control

### 4. Organization and Permissions

- [Team Management](./features/team-management.md)
- [User Management](./features/user-management.md)
- [Job Isolation](./features/job-isolation.md)

## Recommended Reading Paths

If your current goal is:

### Run an Environment First

1. [Installation](./installation.md)
2. [Configuration](./configuration.md)
3. [Platform Configuration](./features/platform-config.md)

### Write the First Job

1. [Cross-Database Sync and Structured Processing](./cases/data-sync.md)
2. [Job Configuration File](./features/job-structure.md)
3. [Job Management](./features/job-management.md)

### Connect AI Workflows Into the Data Pipeline

1. [AI-Enhanced Processing](./cases/ai-enhanced-processing.md)
2. [Platform Configuration](./features/platform-config.md)
3. [Job Configuration File](./features/job-structure.md)

### Use DPILOT in a Team Environment

1. [Team Collaboration and Governance](./cases/team-collaboration-governance.md)
2. [Team Management](./features/team-management.md)
3. [User Management](./features/user-management.md)
4. [Job Isolation](./features/job-isolation.md)

## Who This Manual Is For

This manual mainly fits three groups:

- People who want to deploy DPILOT and run jobs in practice
- People who want to connect AI workflows into data pipelines
- People who need to manage jobs, users, and platform settings in team environments

## Where To Look First When Something Is Unclear

- Product overview: [What Is DPILOT](../guide/what-is-dpilot.md)
- Core ideas: [Core Concepts](../guide/core-concepts.md)
- Shortest end-to-end demo: [Quick Example](../guide/quick-example.md)
- Which task type fits you: [Use Case Overview](./cases/overview.md)
- Issue reporting: [Issue](https://github.com/sohu-mptc/dpilot/issues)
