# 构建可适配 DPILOT 的 Dify 工作流

当 `workflow_functions` 中声明 `platform: dify` 时，DPILOT 会把一个 Dify workflow 当作 `projection` 中可调用的函数来执行。

这不是“任意 Dify 工作流都能直接接入”的能力。DPILOT 对 Dify workflow 的输入和输出有明确约束。只有满足这些约束的 workflow，才能稳定地作为 function 使用。

本文只讨论这件事：如何设计一个能被 DPILOT 调用的 Dify workflow。

## 先理解 DPILOT 是怎么调用 Dify 的

DPILOT 调用 Dify workflow 时有三个关键事实：

1. DPILOT 会把源表当前行中符合 projection 的数据全都放进 Dify 请求体的 `inputs`
2. DPILOT 调用的是 Dify workflow REST 接口 `/v1/workflows/run`
3. DPILOT 最终从 `workflow_finished` 事件里的 `data.outputs` 读取结果

请求体结构可以理解为：

```json
{
  "inputs": {
    "id": 1,
    "title": "一条新闻标题",
    "content": "一段正文内容"
  },
  "response_mode": "streaming",
  "user": "dify_scheduler"
}
```

这里最重要的点不是字段顺序，而是：

- `inputs` 是 projection 查询出的当前行的全部原始数据
- `response_mode` 固定为 `streaming`

也就是说，DPILOT 不会只挑函数参数里的某一个字段传给 Dify，而是把当前记录的全部字段一起传过去。Dify workflow 应该从这些 `inputs` 中读取自己需要的字段。

## 哪些 Dify workflow 可以接入 DPILOT

一个 Dify workflow 要能作为 DPILOT function 使用，至少需要满足下面这些条件。

### 1. 必须是能通过 workflow REST 接口运行的工作流

DPILOT 调用的是 workflow 接口, 当前仅支持 Dify 的 **工作流** 应用类型, 实际上 **工作流** 应用类型也是 Dify 应用最普遍的应用类型。

### 2. 必须能够接收 `inputs` 对象

DPILOT 会把当前行的所有字段放进 `inputs`。因此，Dify workflow 的输入变量设计需要与源数据字段对齐，或者至少覆盖 workflow 实际依赖的字段。

例如，如果源表里有这些字段：

```json
{
  "id": 1,
  "title": "新闻标题",
  "content": "正文",
  "channel": "sports"
}
```

那么 workflow 可以直接从输入中读取 `title`、`content`、`channel`。

推荐做法是：

- Start 节点显式定义会用到的输入变量
- 工作流 Start 节点变量名在源表中必需存在且数据类型一致
- 不要依赖额外的手工拼装输入

### 3. 必须在最终结果中输出稳定的 `outputs`

DPILOT 不读取中间节点结果，而是读取 workflow 执行结束时的 `workflow_finished.data.outputs`。

这意味着：

- workflow 末端必须能产出结构稳定的输出
- 不能只在中间节点算出结果、但最后没有进入最终 `outputs`

### 4. 最好只输出一个业务结果字段

这是最重要的适配约束。

DPILOT 当前不会按输出字段名精确选取结果，而是从 `outputs` 中跳过 `app_id` 和 `workflow_run_id` 后，取第一个业务字段值作为 **工作流函数** 的返回值。

** 这里还要特别注意一个实现细节：**

- 如果 workflow 一次输出多个业务字段，DPILOT 实际取到哪个字段值都有可能
- 这也是为什么推荐 Dify workflow 最终只输出一个业务结果字段

因此，下面这种输出是推荐的：

```json
{
  "sentiment": "positive"
}
```

下面这种输出不推荐：

```json
{
  "score": 0.92,
  "label": "positive"
}
```

原因不是 Dify 不能这样输出，而是 DPILOT 当前只会消费其中一个值。多输出字段会让结果变得不确定。

如果你希望把结果写入：

```yaml
projection: "*, dify_analyze(content) as analysis"
```

那么最稳妥的做法就是让 Dify workflow 最终只输出一个结果字段，例如：

```json
{
  "result": "positive"
}
```

这样 DPILOT 取到的单个值会写入 `analysis` 字段。

### 5. 失败和空输出要有可预期行为

如果出现下面这些情况，DPILOT 侧会把这次 workflow 调用视为失败或无效：

- 最后没有收到 `workflow_finished`
- `workflow_finished` 的状态不是 `succeeded` 或 `partial-succeeded`
- workflow 没有输出结果

因此，建议在 Dify workflow 中：

- 对异常路径做明确处理
- 尽量保证成功路径下始终输出一个稳定字段
- 不要让不同分支输出结构差异过大

## DPILOT 如何把返回值写回作业结果

在 DPILOT 看来，Dify workflow 的调用结果本质上就是一个函数返回值。

例如：

```yaml
projection: "id, title, dify_analyze(content) as analysis"
```

这句配置表达的是：

- `content` 所在的当前行会被整体传入 Dify workflow
- Dify workflow 返回一个结果值
- 这个值最终写入 `analysis` 字段

这里要特别注意：

- Dify `outputs` 里的字段名，不会直接成为 sink 里的字段名
- sink 最终字段名由 `projection` 里的 `as analysis` 决定

所以，Dify 末端输出叫 `result`、`sentiment` 还是 `final_answer`，对 DPILOT 来说并不重要。真正重要的是：最终只能稳定返回一个业务值。

## 一个完整示例：projection 如何变成最终落库字段

下面用一个固定例子，按实际执行链路说明：

```yaml
projection: "id, content, dify_analyze(content) as analysis"
```

假设 `job.yaml` 中相关配置是：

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

假设源表当前读到一行数据：

```json
{
  "id": 101,
  "content": "这是一篇关于新能源行业的新闻"
}
```

目标是最终写入：

```json
{
  "id": 101,
  "content": "这是一篇关于新能源行业的新闻",
  "analysis": "新能源"
}
```

其中 `analysis` 的值来自 Dify workflow 的返回结果。

### 第 1 步：解析 projection

DPILOT 会先把这条 projection 拆成两部分：

- 普通字段：`id`、`content`
- 函数调用：`dify_analyze(content) as analysis`

这里会提取出三个关键信息：

- 函数名：`dify_analyze`
- 函数参数中的源字段：`content`
- 目标别名字段：`analysis`

这一步决定了两件事：

- source 至少要把 `content` 读出来
- workflow 返回的结果最终要写入 `analysis`

### 第 2 步：从 source 读取当前行

source 侧会根据 projection 推导需要查询哪些字段。对于这个例子，至少会读取：

```json
{
  "id": 101,
  "content": "这是一篇关于新能源行业的新闻"
}
```

这里容易误解的一点是：

- `dify_analyze(content)` 中的 `content` 会影响 source 查询哪些字段
- 但它不等于“Dify 调用时只会收到 content”

### 第 3 步：为这一行创建 DataRecord

每读到一行数据，DPILOT 都会创建一个内部记录对象。可以把它理解成：

```json
{
  "inputs": {
    "id": 101,
    "content": "这是一篇关于新能源行业的新闻"
  },
  "pending_fields": {
    "analysis": null
  }
}
```

这里有两个关键点：

- 原始行数据会进入 `inputs`
- projection 中函数别名 `analysis` 会被登记成一个待回填字段

### 第 4 步：为函数调用建立任务组

因为 projection 中有 `dify_analyze(content) as analysis`，DPILOT 会为这次函数调用建立一个 Dify task group。

这个 task group 绑定的是：

- 函数：`dify_analyze`
- 回填字段：`analysis`

也就是说，从这一刻开始，DPILOT 关心的是“这次 workflow 的返回值最终写到 `analysis`”，而不是“Dify outputs 里会不会有一个同名字段叫 analysis”。

### 第 5 步：调用 Dify workflow

真正发给 Dify 的请求，传入的是整行 `inputs`，不是单独把 `content` 当成请求体。

请求体可以理解为：

```json
{
  "inputs": {
    "id": 101,
    "content": "这是一篇关于新能源行业的新闻"
  },
  "response_mode": "streaming",
  "user": "dify_scheduler"
}
```

因此这个例子里虽然函数写法是：

```yaml
dify_analyze(content) as analysis
```

但 Dify workflow 实际可以从整行输入中读取：

- `id`
- `content`

如果当前行里还有其他字段，也会一起进入 `inputs`。

### 第 6 步：读取 Dify 最终输出

假设 Dify workflow 最终返回的 `workflow_finished.data.outputs` 是：

```json
{
  "result": "新能源",
  "app_id": "app-xxx",
  "workflow_run_id": "run-yyy"
}
```

DPILOT 不会按字段名把 `result` 映射成 `analysis`。  
它真正做的是：

1. 读取 `workflow_finished.data.outputs`
2. 跳过 `app_id` 和 `workflow_run_id`
3. 取到第一个业务值 `"新能源"`

所以这一步拿到的函数返回值，本质上是：

```json
"新能源"
```

而不是：

```json
{
  "result": "新能源"
}
```

### 第 7 步：把 workflow 返回值写回 analysis

进入输出阶段后，DPILOT 会把上一步选出来的单个业务值写回 projection 指定的别名字段。

在这个例子里，效果等价于：

```text
analysis = "新能源"
```

回填后的结果可以理解成：

```json
{
  "inputs": {
    "id": 101,
    "content": "这是一篇关于新能源行业的新闻"
  },
  "pending_fields": {
    "analysis": "新能源"
  }
}
```

这里就是整个“匹配”的关键：

- Dify outputs 字段名是 `result`
- sink 最终字段名是 `analysis`
- 两者不是按同名匹配
- 真正起决定作用的是 projection 里的 `as analysis`

### 第 8 步：合并原始字段和函数结果，写入 sink

当这条记录里所有函数字段都回填完成后，DPILOT 会把原始输入字段和函数结果合并，得到最终写入 sink 的数据：

```json
{
  "id": 101,
  "content": "这是一篇关于新能源行业的新闻",
  "analysis": "新能源"
}
```

然后把这条结果写入：

```text
ads.news_result
```

## 这个例子真正说明了什么

对于下面这条配置：

```yaml
projection: "id, content, dify_analyze(content) as analysis"
```

它的真实语义不是：

- 只把 `content` 传给 Dify
- 再从 Dify outputs 中寻找名为 `analysis` 的字段

而是：

- `content` 用于声明这个函数依赖哪一个源字段
- Dify 实际收到的是当前行整条数据
- DPILOT 只从 `workflow_finished.data.outputs` 中取一个业务值
- `as analysis` 决定这个业务值最终写入 sink 的哪一列

所以最终落库字段 `analysis` 的来源，来自 projection 的别名定义，不来自 Dify outputs 中的字段名。

## 如何设计一个适配 DPILOT 的 Dify workflow

可以按下面的方式来构建。

### 第一步：先确定 function 要返回什么

先不要从节点开始搭，而是先决定这个 function 在 `projection` 里到底返回什么。

例如：

- 返回一个情感标签
- 返回一个摘要字符串
- 返回一个分类结果
- 返回一个结构化 JSON 字符串

如果你一开始就希望它返回多个独立字段，那么它当前就不适合直接作为 DPILOT function 使用。

### 第二步：按源表字段设计输入变量

假设源表里有：

- `title`
- `content`
- `channel`

那就在 Dify workflow 的起点把这些字段当作输入变量使用。

推荐原则：

- 输入变量名与源表字段名保持一致
- workflow 中只读取需要的字段
- 不在 DPILOT 侧额外做专用参数转换

### 第三步：中间节点自由编排，但不要让输出漂移

中间节点可以是：

- LLM
- 代码节点
- 模板转换
- 条件分支
- 变量聚合

这些都没有问题。DPILOT 不关心中间怎么处理，只关心最终输出契约是否稳定。

因此，中间链路再复杂，末端也应该统一收口。

### 第四步：在末端统一整理为单值输出

推荐在 workflow 结束前增加一个“结果整形”步骤，把最终结果整理成单一输出字段。

例如统一输出为：

```json
{
  "result": "体育"
}
```

或者：

```json
{
  "result": "{\"label\":\"体育\",\"score\":0.92}"
}
```

如果你确实需要更复杂结构，建议把复杂对象整体序列化成一个字符串字段返回，而不是拆成多个输出字段。

## 一个推荐示例

假设你想把文章正文送入 Dify，得到一个分类结果，并写入目标表的 `category` 字段。

作业配置可以写成：

```yaml
transforms:
  - source_table: news.articles
    sink_table: ads.article_tags
    projection: "id, title, content, article_category(content) as category"
    incremental_field: id
    incremental_order: ASC

workflow_functions:
  - name: article_category
    platform: dify
    appid: your-dify-appid
```

此时推荐的 Dify workflow 设计是：

1. Start 节点接收 `content`
2. 中间使用 LLM 或分类逻辑分析文章内容
3. End 节点只输出一个字段，例如 `result`

最终输出示例：

```json
{
  "result": "体育"
}
```

DPILOT 会把这个单值写入 sink 的 `category` 字段。

## 一个常见反例

下面这种 workflow 设计通常不适合作为 DPILOT function：

```json
{
  "category": "体育",
  "score": 0.92,
  "reason": "文章主要讨论比赛结果"
}
```

原因是 DPILOT 当前不会按 key 精确选择 `category`，而是只取一个业务值。这样会导致结果不可控。

如果你确实需要这三个信息，可以考虑：

- 只返回一个最关键字段
- 或者把三者封装成一个 JSON 字符串，作为单字段返回

## 常见误区

### 误区 1：以为 DPILOT 会只把函数参数对应字段传给 Dify

不是。DPILOT 传的是整条记录。

### 误区 2：以为 Dify 输出字段名会直接映射到 sink 字段

不是。sink 字段名由 `projection` 中的别名决定。

### 误区 3：以为可以稳定返回多个字段

当前不行。DPILOT 只适合消费单个业务返回值。

### 误区 4：中间节点算出了结果，就等于 DPILOT 能读到结果

不是。结果必须进入最终 `workflow_finished.data.outputs`。

## 与现有 workflow_functions 配置的关系

如果你只是想了解 `workflow_functions` 字段本身怎么写，先看：

- [工作流函数](../../guide/core-concepts/workflow-functions.md)
- [Job 配置文件参考](../features/job-structure.md)

如果你已经准备在 Dify 中搭一个能接入 DPILOT 的 workflow，那么本文就是对应的实现指南。

## 结论

对 DPILOT 来说，一个可接入的 Dify workflow 本质上应该像一个“单输入上下文、单返回值”的函数。

最稳妥的设计方式是：

- 输入变量与源数据字段对齐
- 调用时接受整行 `inputs`
- 末端只输出一个稳定业务字段
- 在 `projection` 中用 `as xxx` 决定最终落库字段名

这样设计出来的 Dify workflow，才能稳定地作为 DPILOT 的 function 使用。
