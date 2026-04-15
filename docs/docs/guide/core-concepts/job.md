# Job

Job is one of the core concepts in DPILOT. It is the user-submitted definition of a data processing task.

In DPILOT, a job is a YAML file, usually `job.yaml`. It does not only describe data synchronization. It also describes data sources, destinations, field processing logic, and workflow function integration in one configuration artifact.

## Job Structure (YAML)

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
    projection: "*, dpilot_add_score(score) as dpilot_score, n8n_process_score(score) as n8n_score"
    incremental_field: id
    incremental_order: ASC
    description: "Example transform 1"
  - source_table: users.scores_demo2
    sink_table: users.scores_demo2
    projection: "*, dify_analyze_content(content) as content_analysis"
    incremental_field: id
    incremental_order: ASC
    description: "Example transform 2"

# Workflow functions
workflow_functions:
  - name: dpilot_add_score
    platform: dpilot
    appid: df5edd35-956d-4c50-920f-61cd1cc144d0
  - name: dify_analyze_content
    platform: dify
    appid: 689d8250-c92f-4cec-9baa-7b761091a272
  - name: n8n_process_score
    platform: n8n
    appid: /webhook/e780e1c5-6aba-42b8-a0cd-e6ea7612f8b2
```

- `workflow_functions` can define multiple workflow functions from multiple platforms
- `transforms` can define multiple transform blocks, and their `projection` expressions can call those functions directly
- `transform.source_table` points to a table in the `source` database
- `transform.sink_table` points to a table in the `sink` database

For DPILOT, the value of a job is not just "writing a task down". It is the way to bring SQL, scripts, and platform calls into one job model that can support large-scale data processing, AI workflow integration, and production runtime management together.
