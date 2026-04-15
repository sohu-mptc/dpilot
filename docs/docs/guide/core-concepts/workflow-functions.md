# Workflow Functions

Workflow functions are one of DPILOT's most important design ideas and the concrete expression of Workflow as Function.

DPILOT supports data processing between `source` and `sink` in a SQL-like way. In that process, a workflow is no longer only an external call outside the pipeline. It can be written directly into `projection` like a normal function and participate in field processing, analysis, generation, and structured transformation.

This means that when an enterprise processes large amounts of articles, news, comments, or business records, it can connect AI workflows directly into the production data path instead of building an extra service layer to call the AI platform row by row.

## Supported Platforms

Users can combine workflow functions from `dify`, `dpilot`, and `n8n` inside one job.

| Platform | Description |
| --- | --- |
| `dify` | Use the Dify execution engine to execute a workflow defined on Dify |
| `dpilot` | Use the DPILOT execution engine to execute a workflow defined on Dify |
| `n8n` | Use the N8N execution engine to execute an N8N workflow |

## Configuration Example

```yaml
transforms:
  - source_table: users.scores
    sink_table: users.scores
    projection: "*, math_add(score) as score"

workflow_functions:
  - name: math_add
    platform: dify
    appid: 303025cc-a1d1-4f13-a38e-41876d85fb21
```

- A workflow exists on Dify, with appId `303025cc-a1d1-4f13-a38e-41876d85fb21`
- It is exposed as the function `math_add`
- During execution, it participates in the current data processing flow like a normal function
- In this example, it is executed by the Dify engine

For example, you can call workflows for classification, summarization, sentiment analysis, or keyword extraction on ingested article content, then write the results directly into new columns in the target table.

## Switching Platforms

You only need to change the `platform` field. The function can still be called in the same `projection` expression, while the underlying executor changes.
