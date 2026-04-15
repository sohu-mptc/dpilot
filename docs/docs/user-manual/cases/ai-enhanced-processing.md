# AI-Enhanced Content Processing

## Scenario Definition

This scenario is for teams that need to use AI capabilities continuously inside production data pipelines. Users do not only want to move and process data. They also want to connect AI workflows during batch execution so fields can be analyzed, extracted, classified, reviewed, generated, or tagged.

It is especially suitable for articles, news, comments, and other business text. After the data is ingested into a source system, Dify or N8N workflows can further label content, extract information, classify it, run sentiment analysis, generate summaries, and produce structured results for downstream systems.

The hard part is usually not whether AI workflows exist. The hard part is how to connect AI capabilities reliably to formal data pipelines, keep them running under high concurrency and high throughput, and avoid falling back to manual calls, temporary scripts, or loosely connected APIs.

This is DPILOT's most differentiated scenario. Through Workflow as Function, DPILOT packages AI workflows as functions that can be called directly inside `projection`, so AI capabilities enter the data path like ordinary functions.

## Typical Users

- AI application teams
- Data engineering teams
- Content, moderation, and operations engineering teams
- Teams that want to connect Dify, DPILOT, or N8N workflows into data pipelines

## Problems Users Need To Solve

- AI workflows already exist in Dify or N8N, but are hard to connect to formal batch pipelines
- Traditional ETL tools are good at moving data, but not at executing complex AI logic
- Building a dedicated service layer to call AI platforms is expensive to build and maintain
- Calling AI workflows manually row by row is not feasible for batch workloads

## How DPILOT Solves It

- Configure Dify, DPilot, or N8N connections on the platform
- Register workflows as `workflow_functions`
- Call those functions in `projection` with a SQL-like or UDF-like style
- Merge workflow outputs with original fields and write them back to the target table
- Manage functions, jobs, and execution status in the Portal

## What This Scenario Overview Should Emphasize

- The user already has a data pipeline and wants to add AI capabilities into it
- The key value of DPILOT is embedding AI workflows into large-scale data processing
- Workflow as Function is the core concept and should be the main thread
- The best example is one where articles, news, or comments are analyzed during processing and converted into structured fields

## Typical Example

For example, ingest articles, news, or comments from MySQL or Kafka into DPILOT, and during processing:

- Call workflows for topic classification, keyword extraction, sentiment analysis, summarization, or risk detection
- Generate labels, scores, summaries, and structured fields
- Write both original content and AI output into PostgreSQL, Doris, or Elasticsearch

This fits content analysis, label generation, text moderation, public opinion analysis, and archival pipelines.
