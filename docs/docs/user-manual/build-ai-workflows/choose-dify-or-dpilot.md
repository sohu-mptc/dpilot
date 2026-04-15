# Choose Dify or DPILOT

When integrating a Dify workflow into DPILOT, `workflow_functions` can use `platform` to choose whether the workflow is executed by Dify or by DPILOT.

Both options are for the same kind of workflow. The workflow is still designed in the Dify Web UI, and its input variables, node composition, and final output still follow the Dify workflow model. The main difference is not how the workflow is built, but which engine executes it.

Before choosing an execution engine, keep one rule clear: whether you use `platform: dify` or `platform: dpilot`, the final workflow output should still satisfy DPILOT's compatibility requirements. In particular, the recommended pattern is to output one stable business result field.

## What They Have in Common

At the workflow-design level, Dify and DPILOT are very similar.

The common points are:

1. Workflows are created and arranged in the Dify Web UI
2. Start node inputs should still align with source data fields
3. Intermediate nodes are still organized as normal Dify workflow nodes
4. Final output should still satisfy DPILOT's result-reading constraints

In practice, the same workflow usually does not need to be rebuilt. In most cases, switching between the two execution engines only requires changing `platform` in `workflow_functions`.

## When To Choose Dify

If the workflow is still being developed, validated, or frequently debugged, prefer `platform: dify`.

Dify's main strengths are compatibility and observability:

1. It uses Dify's native execution engine, so it fully supports the nodes and components available in the Dify Web UI
2. Every workflow run is recorded in the Dify workflow Logs module, which makes it easier to inspect the full execution path and debug issues
3. Risky operations are isolated by Dify's sandbox, which is better suited for workflows written by users who are not fully trusted

Dify is better suited to low or moderate concurrency scenarios where the heavier execution path is acceptable. Be aware of these limitations:

1. Execution happens at the whole-workflow level. If a run is interrupted, it usually needs to start over, so completed node results are hard to reuse
2. Workflow calls do not provide job-oriented traffic control, so high concurrency can overload the Dify service
3. The execution path includes more platform logic and database IO, which makes each run heavier
4. In high-concurrency or large-data-volume jobs, the Dify database can become a bottleneck and affect workflow execution performance

## When To Choose DPILOT

If the workflow is already stable and the job needs to process high concurrency or large data volumes, switch to `platform: dpilot`.

DPILOT's main strengths are execution efficiency and job scheduling:

1. Its workflow execution engine is implemented in Go, with a lighter execution path and less redundant database IO
2. Scheduling works at the workflow-node level, so failed runs can retry from node-level breakpoints instead of wasting already completed work
3. It supports job-side traffic control, and intermediate workflow results are not written to the database, which makes it a better fit for high-concurrency and large-data-volume processing

Choosing DPILOT also comes with constraints:

1. It currently supports common Dify workflow node types, but does not guarantee coverage for every component in the Dify Web UI
2. Runtime details are mainly inspected through DPILOT logs, so debugging is less direct than using Dify's workflow Logs module
3. Node logic runs inside the DPILOT process, so workflow authors should be trusted and high-risk operations should be controlled

## Recommended Path

The recommended rollout path is staged:

1. Develop the workflow in the Dify Web UI
2. Integrate it into DPILOT with `platform: dify`, then run it for a period of time on real or near-real data
3. Use Dify's Logs module to debug input, output, and exception branches until the workflow is stable
4. After the workflow is stable, change the function's `platform` in `workflow_functions` from `dify` to `dpilot`

Example:

```yaml
workflow_functions:
  - name: article_category
    platform: dify
    appid: your-dify-appid
```

After the workflow is stable, switch to:

```yaml
workflow_functions:
  - name: article_category
    platform: dpilot
    appid: your-dify-appid
```

This path lets you first use Dify's full component compatibility and debugging experience to validate the workflow logic. Once the workflow is stable, DPILOT can take over production jobs with better execution efficiency, node-level retry, and traffic control.
