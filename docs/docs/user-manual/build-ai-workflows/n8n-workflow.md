# Build N8N Workflows That Fit DPILOT

When `platform: n8n` is declared in `workflow_functions`, DPILOT executes an N8N workflow as a function callable from `projection`.

This still does not mean any N8N workflow can be integrated directly. DPILOT has its own constraints on how it sends requests to an N8N workflow and how it reads the return value. Only workflows that follow those constraints can be used reliably as functions.

This page focuses on one topic only: how to design an N8N workflow that DPILOT can call safely.

## First Understand How DPILOT Calls N8N

Three facts matter when DPILOT calls an N8N workflow:

1. DPILOT sends the entire current source row directly as the HTTP POST body to N8N
2. In the N8N case, `workflow_functions.appid` is not an AppID. It is the webhook path
3. DPILOT takes one business value from the JSON object returned by N8N and treats it as the function return value

The request body looks like this:

```json
{
  "id": 1,
  "title": "A news headline",
  "content": "A paragraph of article content"
}
```

The URL looks like this:

```text
{platformURL}{webhookPath}
```

For example:

```yaml
workflow_functions:
  - name: n8n_analyze
    platform: n8n
    appid: /webhook/770de220-aa38-4a76-a45a-1198f3ccf688
```

If the N8N platform URL configured in the platform settings is:

```text
https://n8ndev.mptc.sohu-inc.com
```

then DPILOT calls:

```text
https://n8ndev.mptc.sohu-inc.com/webhook/770de220-aa38-4a76-a45a-1198f3ccf688
```

## Which N8N Workflows Can Be Integrated Into DPILOT

To work as a DPILOT function, an N8N workflow should satisfy at least the following conditions.

### 1. It Must Be Directly Callable Through a Webhook

DPILOT calls the N8N webhook URL directly. It does not trigger a workflow manually from the page, and it does not rely on an asynchronous callback style of integration.

So the workflow must expose a webhook entry that can be called directly through HTTP POST.

### 2. It Must Accept the Full Record as a JSON Request Body

DPILOT does not send only the single field referenced in the function arguments. It sends the whole current row directly as the JSON body.

For example, if the current row is:

```json
{
  "id": 1,
  "title": "News headline",
  "content": "Article body",
  "channel": "sports"
}
```

then the N8N workflow should be able to read those fields directly from the request JSON.

Recommended practice:

- Let the webhook node explicitly receive a JSON body
- Let downstream nodes read the business fields directly by name
- Do not depend on an extra parameter-reassembly layer

### 3. It Must Return a JSON Object

DPILOT parses the N8N HTTP response body as a JSON object into `map[string]any`.

That means:

- The response must be valid JSON
- The safest format is a JSON object
- Do not return plain text, HTML, or an unstable array structure

### 4. It Should Ideally Return Only One Business Result Field

This is the most important compatibility constraint.

DPILOT does not currently select a result by response field name. Instead, it takes the first business value from the returned JSON object as the function return value.

So this response is recommended:

```json
{
  "result": "positive"
}
```

This response is not recommended:

```json
{
  "score": 0.92,
  "label": "positive"
}
```

The issue is not that N8N cannot return both fields. The issue is that DPILOT currently consumes only one of them, so multi-field output makes the result uncertain.

### 5. Failure Responses Should Be Clear

If the webhook call fails, or if the HTTP status code is not 2xx, DPILOT treats the workflow call as failed.

So the recommended behavior is:

- On the success path, always return a 2xx status and a stable JSON object
- On the failure path, return a clear error instead of a structurally invalid success-looking payload
- Do not let different branches return completely different response formats

## How DPILOT Writes the Return Value Back Into Job Results

From DPILOT's perspective, the result of calling an N8N workflow is also just a function return value.

For example:

```yaml
projection: "id, title, n8n_analyze(content) as analysis"
```

This configuration means:

- The full current row is sent as JSON to the N8N webhook
- N8N returns a JSON object
- DPILOT takes one business value from that object
- That value is finally written into the `analysis` field

One important detail:

- The field names in the N8N response JSON do not directly become sink field names
- The final sink field name is determined by `as analysis` in `projection`

## How To Design an N8N Workflow That Fits DPILOT

You can build it in the following way.

### Step 1: Decide What the Function Should Return

First decide what this function should return in `projection`.

For example:

- A summary string
- A classification result
- A tag
- A structured JSON string

If you want to return multiple independent fields in one call, then it is not currently a good fit for direct use as a DPILOT function.

### Step 2: Use a Webhook as the Entry Node

The recommended pattern is to start the workflow with a webhook and receive the JSON body directly.

Recommended principles:

- Keep the webhook URL stable
- Keep input field names aligned with source field names
- Let downstream nodes read the fields they need directly from the request body

### Step 3: Intermediate Nodes Can Be Freely Arranged, but the Response Must Converge

Intermediate nodes can be:

- LLM nodes
- Code nodes
- Conditional branches
- Data transformation nodes
- External HTTP calls

All of that is fine. DPILOT does not care about the internal composition details. It only cares whether the final HTTP response format is stable.

### Step 4: Return Only One Business Field in the Response Node

Recommended final response:

```json
{
  "result": "sports"
}
```

Or:

```json
{
  "result": "{\"label\":\"sports\",\"score\":0.92}"
}
```

If you really need a more complex structure, it is better to serialize the whole result into one string field instead of splitting it into multiple top-level fields.

## A Recommended Example

Assume you want to send article content into N8N, get a classification result, and write it into the target table field `category`.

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
    platform: n8n
    appid: /webhook/770de220-aa38-4a76-a45a-1198f3ccf688
```

The recommended N8N workflow design is:

1. A Webhook node receives the request
2. Intermediate logic analyzes the article content
3. The final response node returns only one field, for example `result`

Example final response:

```json
{
  "result": "sports"
}
```

DPILOT writes this single value into the sink field `category`.

## A Common Counterexample

This kind of response is usually not suitable as a DPILOT function:

```json
{
  "category": "sports",
  "score": 0.92,
  "reason": "The article mainly discusses the match result"
}
```

The reason is that DPILOT does not currently select `category` precisely by key. It simply takes one business value, which makes the result hard to control.

If you truly need all three pieces of information, consider:

- Returning only the most important field
- Or packaging all three values into a JSON string and returning that as one field

## Common Misunderstandings

### Misunderstanding 1: DPILOT Sends Only the Argument Field to N8N

No. DPILOT sends the entire record.

### Misunderstanding 2: An N8N Response Field Name Directly Maps to a Sink Field

No. The sink field name is determined by the alias in `projection`.

### Misunderstanding 3: Returning Multiple Fields Is Stable

Not at the moment. DPILOT is only suited to consuming one business return value here.

### Misunderstanding 4: `appid` Is Still an Application ID in the N8N Case

No. Here it is actually the webhook path.

## Relationship With Existing `workflow_functions` Configuration

If you only want to know how to write the `workflow_functions` field itself, read:

- [Workflow Functions](../../guide/core-concepts/workflow-functions.md)
- [Job Configuration File Reference](../features/job-structure.md)

If you are already preparing to build an N8N workflow that can be integrated into DPILOT, this page is the corresponding implementation guide.

## Conclusion

For DPILOT, an N8N workflow that can be integrated should behave like a function that accepts a full-row JSON input and returns a single business value.

The safest design is:

- Use a webhook to receive the full record
- Read inputs by source field name
- Return one stable business field
- Use `as xxx` in `projection` to decide the final sink field name

Only then can an N8N workflow behave reliably as a DPILOT function.
