# Platform Configuration

This page explains how external workflow platforms are connected to DPILOT.

The "platform configuration" discussed here means connection information for Dify, DPilot, and N8N. Configuration for the DPILOT service itself, such as its own database, JWT, and logging, is described in [Configuration](../configuration.md).

## What This Page Solves

After the DPILOT service is running, the next step is usually connecting external workflow capabilities. This page answers:

- How to view the database information currently used by DPILOT
- How to configure the Dify platform connection
- How to configure the Dify database required by the DPILOT execution engine
- How to configure the N8N platform connection

After these settings are completed, you can declare workflow capabilities inside `workflow_functions` in `job.yaml` and call them from `projection`.

## Page Structure

The platform configuration page contains three sections:

- **DPILOT Database**: read-only display of the database configuration currently used by the service
- **Dify Configuration**: configure the Dify platform URL
- **N8N Configuration**: configure the N8N platform URL

If you want the built-in DPILOT engine to execute Dify workflows, you also need to provide Dify database settings.

## What To Configure in Different Cases

### Only Want To Call Dify Workflows

Only configure the Dify platform domain. In this case, Dify is used as an external workflow platform.

### Want To Use the DPILOT Execution Engine for Dify Workflows

Besides the Dify domain, you must also configure Dify database access. The DPILOT engine needs it to read workflow definitions and related runtime data.

### Want To Call N8N Workflows

Only the N8N platform domain is required.

## DPILOT Database

This section is read-only and helps you confirm which database the current service is actually using. The displayed information usually includes:

- Database type
- Host
- Port
- Username
- Masked password
- Connection timeout
- SSL mode

These values come from `.env` or environment variables loaded when the service starts. They are not edited on this page.

## Dify Configuration

### Prerequisites

- Dify has already been deployed
- You know the Dify access URL
- If you want to use the DPILOT engine, you also need permission to access the Dify database

### Basic Access

If you only want to call Dify workflow functions from jobs, fill in the Dify domain and save.

![platform-config-1.png](platform-config-1.png)

### Extra Settings for the DPILOT Execution Engine

If you want DPILOT to execute Dify workflows instead of forwarding requests to Dify directly, also fill in the Dify database connection.

![platform-config-2.png](platform-config-2.png)

## N8N Configuration

### Prerequisites

- N8N has already been deployed
- You know the N8N access URL

### Configuration

If you want to call N8N workflow functions in jobs, fill in the N8N domain and save.

![platform-config-3.png](platform-config-3.png)

## How To Verify After Saving

Recommended order:

1. Save the settings on the platform configuration page
2. Declare the related `workflow_functions` in [Job Configuration File](./job-structure.md)
3. Reference the functions from `projection` and run a job to verify the result

## Notes

- Platform settings are stored encrypted in the DPILOT database
- Dify, DPILOT, and N8N can all be configured at the same time
- The specific platform is selected later in `workflow_functions`
- After modification, it is best to test the connection or verify a function call immediately

## Related Pages

- To write functions into jobs: [Job Configuration File](./job-structure.md)
