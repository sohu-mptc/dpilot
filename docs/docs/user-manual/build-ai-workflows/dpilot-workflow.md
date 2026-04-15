# Build DPilot Workflows That Fit DPILOT

First clarify one concept that is easy to confuse:

- A `DPilot workflow` is not a new workflow protocol independent of Dify
- The workflows currently executed by the DPILOT engine are still **Dify workflows** in essence
- So the same design method used for Dify workflows also applies to `DPilot workflow` when it is called by DPILOT

If you have already read [Build Dify Workflows That Fit DPILOT](./dify-workflow.md), this page can be understood as the same explanation restated in the `DPilot workflow` context.

## What `DPilot workflow` Means Here

In the user manual, `DPilot workflow` emphasizes that the workflow is connected and executed by the DPILOT job system. It does not mean that the workflow is defined in a way different from Dify.

In other words:

- Workflow orchestration is still done in Dify
- Workflow input variables, node composition, and final output still follow Dify's capability model
- DPILOT simply registers that Dify workflow as a function callable from `projection`

So in implementation terms, `DPilot workflow` and "a Dify workflow that can be integrated into DPILOT" are the same thing.

## State the Conclusion Up Front

A Dify workflow executed by the DPILOT engine is not different, at the workflow-design level, from a Dify workflow executed by the Dify engine.

That means all of the following still apply:

1. Inputs still come from the Dify workflow `inputs`
2. DPILOT still initiates execution through Dify's `/v1/workflows/run` API
3. The final result is still read from `workflow_finished.data.outputs`
4. To work reliably with DPILOT, the workflow should still output only one business result field at the end
5. The `as xxx` alias in `projection` still decides the final sink field name

So when building a `DPilot workflow`, you do not need to learn a new set of workflow rules. You only need to follow the compatibility rules for Dify workflows.

## Build It the Same Way as a Dify Workflow

When designing a `DPilot workflow` that DPILOT will call, the recommended method is still the same.

### 1. Decide What the Function Should Return

First define what kind of return value this function should produce in `projection`, for example:

- A classification label
- A summary string
- A sentiment result
- A serialized structured JSON string

If you want it to return multiple independent top-level fields at once, it is still not a good fit as the direct return value of a DPILOT function.

### 2. Design Start Inputs Around Source Fields

DPILOT puts the whole current row into `inputs` in the Dify request body.

So the input design principle for a `DPilot workflow` is exactly the same as for a Dify workflow:

- Keep Start node variable names aligned with source field names whenever possible
- Read business fields directly from those input variables inside the workflow
- Do not depend on additional manually assembled parameters

### 3. Intermediate Nodes Can Still Be Freely Arranged

The middle part of the workflow can still use Dify capabilities freely, for example:

- LLM nodes
- Code nodes
- Conditional branches
- Template transformations
- Variable aggregation

DPILOT does not care how the intermediate path is implemented. It only cares whether the final output contract is stable.

### 4. Converge to a Single Output Value at the End

This constraint is also exactly the same as for a Dify workflow.

Recommended final output:

```json
{
  "result": "sports"
}
```

Not recommended:

```json
{
  "category": "sports",
  "score": 0.92,
  "reason": "The article mainly discusses the match result"
}
```

The issue is not that the workflow cannot be designed that way. The issue is that DPILOT currently takes only one business value from the final `outputs`, so multi-field output makes the result uncertain.

## How To Integrate It Into DPILOT

When you use a Dify workflow as a `DPilot workflow`, the configuration shape is almost the same as a Dify workflow function, except that `platform` must be set to `dpilot`.

Note: when using the DPILOT engine to execute a Dify workflow, `platform` must be set to `dpilot`.

```yaml
workflow_functions:
  - name: article_category
    platform: dpilot
    appid: your-dify-appid
```

Then call it inside `projection`:

```yaml
projection: "id, title, content, article_category(content) as category"
```

Its meaning is the same as in [Build Dify Workflows That Fit DPILOT](./dify-workflow.md):

- The full current row is passed to the Dify workflow
- The workflow returns one business value
- That value is written into the `category` field

One more point to emphasize:

- `content` inside `article_category(content)` declares which source field the function depends on
- The Dify workflow actually receives the whole current row, not only `content`
- The final sink field name is determined by `as category`, not by the field name inside Dify `outputs`

## A Recommended Example

Assume you want to send article content into a workflow for classification, then write the classification result into the target table.

The job configuration can be:

```yaml
transforms:
  - source_table: news.articles
    sink_table: ads.article_tags
    projection: "id, title, content, article_category(content) as category"
    incremental_field: id
    incremental_order: ASC

workflow_functions:
  - name: article_category
    platform: dpilot
    appid: your-dify-appid
```

In that case, the recommended `DPilot workflow` design is simply the standard Dify workflow design:

1. The Start node receives source fields such as `content`
2. Intermediate nodes use LLM or other logic to perform classification
3. The End node outputs only one field, for example `result`

Example final output:

```json
{
  "result": "sports"
}
```

DPILOT writes this single value into the sink field `category`.

## Practical Recommendation

If you need to build a `DPilot workflow`, the safest approach is not to treat it as a separate workflow type. Treat it directly as a Dify workflow and follow the same compatibility constraints end to end.

The page to read first is:

- [Build Dify Workflows That Fit DPILOT](./dify-workflow.md)

The core conclusions that can be reused directly are:

- Input variable design is exactly the same
- Internal workflow composition is exactly the same
- Final output constraints are exactly the same
- DPILOT's fill-back logic is exactly the same

So every design rule that applies to "a Dify workflow that fits DPILOT" also applies here to `DPilot workflow`.
