# Workflow Engine

Dify and N8N are both widely used workflow platforms. They are development platforms for workflows, and they are also execution engines for workflows created on those platforms.

In DPILOT, workflow platforms are not just external APIs called once in a while. They are execution components inside a production data pipeline. That means the execution engine's weight, stability, and suitability for high-throughput workloads directly affects the whole pipeline.

Dify is easy to use and convenient for debugging, especially when working with LLM-based workflows. But because its API layer must also support workflow development and debugging, using Dify directly as the production execution engine is not always the best fit for high-concurrency, high-throughput workloads.

The DPILOT workflow execution engine is a lightweight, efficient, stable engine built into DPILOT. It does not take on the role of a workflow development platform. It focuses on executing Dify workflows and is therefore better aligned with production execution needs, especially inside batch data pipelines.

That is why DPILOT supports both external workflow platforms and its own execution engine: the former solves workflow reuse and access, while the latter solves runtime efficiency, stability, and controllability in production.

## Supported Engines

| Engine | Description |
| --- | --- |
| Dify workflow engine | Built into Dify. It can both develop and execute Dify workflows. |
| DPILOT workflow engine | Built into DPILOT. It does not provide workflow development, but it can execute workflows defined on Dify. |
| N8N workflow engine | Built into N8N. It can both develop and execute N8N workflows. |
