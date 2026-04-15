# Data Flow

The full data flow looks like this:

```
Source (read) -> Transform (process) -> Sink (write)
    ↓                 ↓                 ↓
 Batch data     Projection +        Result data
               Workflow Functions
```

The processing sequence is:

```
1. Read data from Source
   ↓
2. Process data according to Transform
   ├─ projection field mapping
   ├─ workflow functions for processing or conversion
   └─ pagination for large tables or incremental execution
   ↓
3. Write data to Sink
```

In DPILOT, this is not just traditional data synchronization. It is also the data path where AI workflows participate in processing.

- `Source` provides batch or continuous data
- `Transform` handles mapping, filtering, calculation, and workflow function invocation
- `Sink` stores the structured output

The key is `projection`. It can do ordinary field processing, and with Workflow as Function it can also call AI workflows for classification, extraction, summarization, review, or tagging directly inside the current data processing path.
