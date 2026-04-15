# Job Configuration File (`job.yaml`) Reference

## Overview

`job.yaml` is the job definition file in DPILOT.

It fully describes a data processing task, including:

- Source connection information
- Sink connection information
- Transform rules
- Workflow functions

With `job.yaml`, you can define the full pipeline from extraction to transformation to loading in one place.

## Overall Structure

A complete `job.yaml` contains the following fields:

```yaml
# Source configuration
source:
  type: mysql
  ip: 10.23.192.124
  port: 3307
  username: dpilot
  password: dpilot123

# Sink configuration
sink:
  type: postgres
  ip: 10.23.192.124
  port: 5433
  username: dpilot
  password: dpilot123

# Transform rules
transforms:
  - source_table: users.scores_demo1
    sink_table: users.scores_demo1
    projection: "*, calculate_score(score) as normalized_score"
    filter: "score > 60"
    incremental_field: id
    incremental_order: ASC
    rownum_order_field: uuid
    description: "Normalize user scores"

# Workflow functions
workflow_functions:
  - name: calculate_score
    platform: dify
    appid: df5edd35-956d-4c50-920f-61cd1cc144d0
```

## Field Details

### 1. `source` (Required)

Defines the connection information for the source database.

| Field | Type | Required | Description | Valid Values |
| --- | --- | --- | --- | --- |
| `type` | string | Yes | Database type | `mysql`, `postgres`, `doris` |
| `ip` | string | Yes | Database host | Valid IP or hostname |
| `port` | integer | Yes | Database port | Integer between 1 and 65535 |
| `username` | string | Yes | Login username | Non-empty string |
| `password` | string | Yes | Login password | Non-empty string |

### 2. `sink` (Required)

Defines the destination database connection. Its structure is the same as `source`.

### 3. `transforms` (Required, At Least One)

Defines how data is moved from source to sink. Multiple transforms are supported.

There are two main patterns:

#### 3.1 Source Table With a Monotonic Field

Use this when the source table has a monotonic field. Configure `incremental_field` and `incremental_order`.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `source_table` | string | Yes | Source table in `database.table` format |
| `sink_table` | string | Yes | Target table in `database.table` format |
| `projection` | string | Yes | Field mapping and function calls |
| `filter` | string | No | Filter condition used when exporting data from `source_table` |
| `incremental_field` | string | Yes | Monotonic field for incremental positioning, such as `id` or `create_time` |
| `incremental_order` | string | Yes | Sort order, `ASC` or `DESC` |
| `description` | string | No | Transform description |

#### 3.2 Source Table Without a Monotonic Field

Use this when the source table does not have a monotonic field but has a stable candidate key.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `source_table` | string | Yes | Source table in `database.table` format |
| `sink_table` | string | Yes | Target table in `database.table` format |
| `projection` | string | Yes | Field mapping and function calls |
| `filter` | string | No | Filter condition used when exporting data from `source_table` |
| `rownum_order_field` | string | Yes | Candidate key or stable ordering field/field group |
| `description` | string | No | Transform description |

#### 3.3 `projection` Examples

```yaml
# Select specific fields
projection: "id, name, email, score"

# Select all fields and override one field
projection: "*, calculate_score(score) as score"

# Rename fields
projection: "id, user_name as name, created_at as created_time"

# Combine with workflow functions
projection: "id, content, summarize(content) as summary, classify(content) as category"
```

### 4. `workflow_functions` (Optional but Required When Used)

Declares workflow functions that can be called from `projection`.

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | Yes | Function name used in `projection` |
| `platform` | string | Yes | Workflow platform: `dify`, `dpilot`, or `n8n` |
| `appid` | string | Yes | Workflow identifier on the target platform |

Example:

```yaml
workflow_functions:
  - name: sentiment_analyze
    platform: dify
    appid: your-dify-appid
  - name: review_content
    platform: n8n
    appid: /webhook/your-n8n-webhook
```

## Practical Recommendations

- Prefer `incremental_field` when possible. It is better for long-running production jobs.
- Use `rownum_order_field` when the source lacks a proper monotonic field.
- Keep `projection` focused on fields actually needed by downstream systems.
- Put reusable AI capabilities into `workflow_functions` instead of embedding platform details into multiple jobs.

## Related Pages

- Runtime behavior: [Job Runtime Principles](./job-running-principles.md)
- Platform access settings: [Platform Configuration](./platform-config.md)
- First end-to-end example: [Quick Example](../../guide/quick-example.md)
