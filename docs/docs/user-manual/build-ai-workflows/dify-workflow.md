# Build Dify Workflows That Fit DPILOT

When `platform: dify` is declared in `workflow_functions`, DPILOT executes a Dify workflow as a function callable from `projection`.

This does not mean any Dify workflow can be plugged in directly. DPILOT has explicit constraints on how it sends input to Dify and how it reads the final result. Only workflows that follow those constraints can be used reliably as functions.

This page focuses on one topic only: how to design a Dify workflow that DPILOT can call safely.

## First Understand How DPILOT Calls Dify

Three facts matter when DPILOT calls a Dify workflow:

1. DPILOT puts all fields from the current source row that participate in the projection into the Dify request body's `inputs`
2. DPILOT calls the Dify workflow REST API at `/v1/workflows/run`
3. DPILOT reads the final result from `workflow_finished.data.outputs`

The request body looks like this:

```json
{
  "inputs": {
    "id": 1,
    "title": "A news headline",
    "content": "A paragraph of article content"
  },
  "response_mode": "streaming",
  "user": "dify_scheduler"
}
```

The key point is not field order. The key points are:

- `inputs` contains the full raw data of the current row selected by the projection
- `response_mode` is always `streaming`

That means DPILOT does not send only one argument field to Dify. It sends the full current record together. The Dify workflow should read the fields it needs from `inputs`.

## Which Dify Workflows Can Be Integrated Into DPILOT

To work as a DPILOT function, a Dify workflow should satisfy at least the following conditions.

### 1. It Must Be a Workflow That Can Run Through the Workflow REST API

DPILOT calls the workflow API. At present it only supports Dify applications of type **Workflow**, which is also the most common Dify application type in practice.

### 2. It Must Accept an `inputs` Object

DPILOT puts all fields from the current row into `inputs`. The input variable design of the Dify workflow should therefore align with the source fields, or at least cover the fields the workflow actually depends on.

For example, if the source row contains:

```json
{
  "id": 1,
  "title": "News headline",
  "content": "Article body",
  "channel": "sports"
}
```

the workflow can read `title`, `content`, and `channel` directly from the input.

Recommended practice:

- Define the variables you use explicitly in the Start node
- Make sure each Start node variable exists in the source row and has the expected data type
- Do not depend on extra manual input assembly outside the workflow

### 3. It Must Produce Stable Final `outputs`

DPILOT does not read intermediate node results. It reads `workflow_finished.data.outputs` after the workflow completes.

That means:

- The workflow must produce a stable final output structure
- It is not enough to compute the result in an intermediate node if nothing reaches the final `outputs`

### 4. It Should Ideally Output Only One Business Result Field

This is the most important compatibility constraint.

DPILOT does not currently select a result by output field name. Instead, it skips `app_id` and `workflow_run_id`, then takes the first business field value from `outputs` as the return value of the workflow function.

One implementation detail matters here:

- If the workflow outputs multiple business fields, the value DPILOT finally picks can become unpredictable
- That is why the recommended pattern is to output only one business result field

This output shape is recommended:

```json
{
  "sentiment": "positive"
}
```

This shape is not recommended:

```json
{
  "score": 0.92,
  "label": "positive"
}
```

The problem is not that Dify cannot output both fields. The problem is that DPILOT currently consumes only one of them, so multi-field output makes the result uncertain.

If you want to write the result into:

```yaml
projection: "*, dify_analyze(content) as analysis"
```

the safest design is to let the Dify workflow output only one final result field, for example:

```json
{
  "result": "positive"
}
```

Then the single value selected by DPILOT is written into the `analysis` field.

### 5. Failure and Empty Output Should Behave Predictably

DPILOT treats the workflow call as failed or invalid if any of the following happens:

- No `workflow_finished` event is received
- The `workflow_finished` status is not `succeeded` or `partial-succeeded`
- The workflow produces no output result

So inside the Dify workflow, it is better to:

- Handle failure branches explicitly
- Always produce one stable output field on the success path
- Avoid large output-structure differences across branches

## How DPILOT Writes the Return Value Back Into Job Results

From DPILOT's point of view, the result of calling a Dify workflow is simply a function return value.

For example:

```yaml
projection: "id, title, dify_analyze(content) as analysis"
```

This configuration means:

- The current row containing `content` is sent to the Dify workflow as a whole
- The Dify workflow returns one value
- That value is finally written into the `analysis` field

One detail is important here:

- The field name inside Dify `outputs` does not directly become the sink field name
- The final sink field name is determined by `as analysis` in `projection`

So whether the Dify workflow outputs `result`, `sentiment`, or `final_answer` does not matter much to DPILOT. What matters is that the workflow returns one stable business value.

## A Complete Example: How `projection` Becomes a Sink Field

Use this configuration as an example:

```yaml
projection: "id, content, dify_analyze(content) as analysis"
```

Assume the related `job.yaml` configuration is:

```yaml
transforms:
  - source_table: public.news
    sink_table: ads.news_result
    projection: "id, content, dify_analyze(content) as analysis"

workflow_functions:
  - name: dify_analyze
    platform: dify
    appid: app-xxx
```

Assume the current source row is:

```json
{
  "id": 101,
  "content": "This is a news article about the new energy industry"
}
```

The target result should become:

```json
{
  "id": 101,
  "content": "This is a news article about the new energy industry",
  "analysis": "new energy"
}
```

Here, `analysis` comes from the Dify workflow return value.

### Step 1: Parse `projection`

DPILOT first splits this projection into two parts:

- Regular fields: `id`, `content`
- Function call: `dify_analyze(content) as analysis`

From that it extracts three key pieces of information:

- Function name: `dify_analyze`
- Source field referenced in the function arguments: `content`
- Target alias field: `analysis`

This step determines two things:

- The source side must at least read `content`
- The workflow return value will finally be written into `analysis`

### Step 2: Read the Current Row From the Source

The source side derives which fields to query based on the projection. In this example it reads at least:

```json
{
  "id": 101,
  "content": "This is a news article about the new energy industry"
}
```

An easy misunderstanding here is:

- `content` inside `dify_analyze(content)` affects which source fields are queried
- But it does not mean Dify receives only `content`

### Step 3: Create a `DataRecord` for the Row

For each row read from the source, DPILOT creates an internal record object. You can think of it as:

```json
{
  "inputs": {
    "id": 101,
    "content": "This is a news article about the new energy industry"
  },
  "pending_fields": {
    "analysis": null
  }
}
```

Two points matter here:

- The raw row data goes into `inputs`
- The function alias `analysis` from the projection is registered as a field waiting to be filled back

### Step 4: Create a Task Group for the Function Call

Because the projection contains `dify_analyze(content) as analysis`, DPILOT creates a Dify task group for this function call.

This task group binds:

- Function: `dify_analyze`
- Fill-back field: `analysis`

From this point on, DPILOT cares about one thing: the return value of this workflow will eventually be written into `analysis`. It does not care whether Dify `outputs` contains a field also named `analysis`.

### Step 5: Call the Dify Workflow

The actual request sent to Dify contains the full-row `inputs`, not `content` alone as the request body.

The request body looks like this:

```json
{
  "inputs": {
    "id": 101,
    "content": "This is a news article about the new energy industry"
  },
  "response_mode": "streaming",
  "user": "dify_scheduler"
}
```

So even though the function call is written as:

```yaml
dify_analyze(content) as analysis
```

the Dify workflow can still read the whole row input, including:

- `id`
- `content`

If the current row contains other fields, they also enter `inputs`.

### Step 6: Read the Final Dify Output

Assume the Dify workflow eventually returns this `workflow_finished.data.outputs` value:

```json
{
  "result": "new energy",
  "app_id": "app-xxx",
  "workflow_run_id": "run-yyy"
}
```

DPILOT does not map `result` to `analysis` by field name. What it actually does is:

1. Read `workflow_finished.data.outputs`
2. Skip `app_id` and `workflow_run_id`
3. Take the first business value, `"new energy"`

So the function return value obtained at this step is essentially:

```json
"new energy"
```

rather than:

```json
{
  "result": "new energy"
}
```

### Step 7: Write the Workflow Return Value Back Into `analysis`

In the output phase, DPILOT writes the single business value selected in the previous step back into the alias field defined in the projection.

In this example, the effect is:

```text
analysis = "new energy"
```

The filled-back result can be understood as:

```json
{
  "inputs": {
    "id": 101,
    "content": "This is a news article about the new energy industry"
  },
  "pending_fields": {
    "analysis": "new energy"
  }
}
```

This is the core of the matching logic:

- The Dify output field is `result`
- The final sink field is `analysis`
- They are not matched by identical names
- What really decides the sink field is `as analysis` in the projection

### Step 8: Merge Original Fields and Function Results, Then Write to the Sink

Once all function-result fields for the record have been filled back, DPILOT merges the original input fields and function results into the final sink row:

```json
{
  "id": 101,
  "content": "This is a news article about the new energy industry",
  "analysis": "new energy"
}
```

It then writes that row into:

```text
ads.news_result
```

## What This Example Really Shows

For this configuration:

```yaml
projection: "id, content, dify_analyze(content) as analysis"
```

its real semantics are not:

- Send only `content` to Dify
- Then look for a field named `analysis` inside Dify outputs

Instead, the actual meaning is:

- `content` declares which source field this function depends on
- Dify actually receives the full current row
- DPILOT takes only one business value from `workflow_finished.data.outputs`
- `as analysis` decides which sink column receives that value

So the final sink field `analysis` comes from the alias defined in the projection, not from any field name inside Dify outputs.

## How To Design a Dify Workflow That Fits DPILOT

Build it with the following sequence.

### Step 1: Decide What the Function Should Return

Do not start from nodes. Start by deciding what the function in `projection` should return.

For example:

- A sentiment label
- A summary string
- A classification result
- A serialized structured JSON string

If you already know you need multiple independent fields returned at the top level, then it is not a good fit for direct use as a DPILOT function in its current form.

### Step 2: Design Start-Node Input Variables Around Source Fields

DPILOT puts the whole current row into `inputs` in the Dify request body.

So the input design principles for a Dify workflow are:

- Keep Start node variable names aligned with source field names when possible
- Let the workflow read business fields directly from those input variables
- Do not rely on extra manually assembled parameters

### Step 3: You Can Freely Design Intermediate Nodes

The intermediate chain can use Dify capabilities freely, for example:

- LLM nodes
- Code nodes
- Conditional branches
- Template transformations
- Variable aggregation

DPILOT does not care how the intermediate process is implemented. It only cares whether the final output contract is stable.

### Step 4: Converge to a Single Output Value at the End

This constraint is the same as above.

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

## Common Misunderstandings

### Misunderstanding 1: DPILOT Sends Only the Argument Field to Dify

No. DPILOT sends the whole record.

### Misunderstanding 2: A Dify Output Field Name Directly Becomes the Sink Field Name

No. The sink field name is determined by the alias in `projection`.

### Misunderstanding 3: Returning Multiple Fields Is Stable

Not at the moment. DPILOT is designed to consume a single business return value here.

## Relationship With Existing `workflow_functions` Configuration

If you only want to know how to write the `workflow_functions` field itself, read:

- [Workflow Functions](../../guide/core-concepts/workflow-functions.md)
- [Job Configuration File Reference](../features/job-structure.md)

If you are already preparing to build a Dify workflow that can be integrated into DPILOT, this page is the implementation guide for that.

## Conclusion

From DPILOT's point of view, a Dify workflow that fits integration should behave like a function that accepts full-row input through `inputs` and returns one stable business value.

The safest design is:

- Read the whole current record from `inputs`
- Let the workflow consume source fields by their original names
- Return one stable business field at the end
- Use `as xxx` in `projection` to decide the final sink field name

Only with that design can a Dify workflow behave reliably as a DPILOT function.
