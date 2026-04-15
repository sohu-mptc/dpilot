# 构建可适配 DPILOT 的 N8N 工作流

当 `workflow_functions` 中声明 `platform: n8n` 时，DPILOT 会把一个 N8N workflow 当作 `projection` 中可调用的函数来执行。

这同样不是“任意 N8N 工作流都能直接接入”的能力。DPILOT 对 N8N workflow 的请求方式和结果读取方式有自己的约束。只有满足这些约束的 workflow，才能稳定地作为 function 使用。

本文只讨论这件事：如何设计一个能被 DPILOT 调用的 N8N workflow。

## 先理解 DPILOT 是怎么调用 N8N 的

DPILOT 调用 N8N workflow 时有三个关键事实：

1. DPILOT 会把源表当前行的整条数据直接作为 HTTP POST 请求体发送给 N8N
2. `workflow_functions.appid` 在 N8N 场景下不是 AppID，而是 webhook 路径
3. DPILOT 会把 N8N 返回 JSON 对象中的一个业务值当作 function 返回值

请求体结构可以理解为：

```json
{
  "id": 1,
  "title": "一条新闻标题",
  "content": "一段正文内容"
}
```

URL 结构可以理解为：

```text
{platformURL}{webhookPath}
```

例如：

```yaml
workflow_functions:
  - name: n8n_analyze
    platform: n8n
    appid: /webhook/770de220-aa38-4a76-a45a-1198f3ccf688
```

如果平台配置中的 N8N 地址是：

```text
https://n8ndev.mptc.sohu-inc.com
```

那么 DPILOT 会调用：

```text
https://n8ndev.mptc.sohu-inc.com/webhook/770de220-aa38-4a76-a45a-1198f3ccf688
```

## 哪些 N8N workflow 可以接入 DPILOT

一个 N8N workflow 要能作为 DPILOT function 使用，至少需要满足下面这些条件。

### 1. 必须能通过 webhook 方式直接调用

DPILOT 调用的是 N8N 的 webhook URL，而不是页面手工触发，也不是某种异步回调式集成。

因此，这个 workflow 必须具备一个可直接 POST 调用的 webhook 入口。

### 2. 必须能够接收整条记录作为 JSON 请求体

DPILOT 不会只传函数参数对应的单个字段，而是把当前行的整条数据直接作为 JSON body 发给 N8N。

例如，如果当前记录是：

```json
{
  "id": 1,
  "title": "新闻标题",
  "content": "正文",
  "channel": "sports"
}
```

那么 N8N workflow 应该能够直接从请求 JSON 中读取这些字段。

推荐做法是：

- webhook 节点明确接收 JSON body
- 下游节点按字段名直接读取业务需要的字段
- 不要依赖额外的参数重组层

### 3. 必须返回一个 JSON 对象

DPILOT 会把 N8N 的 HTTP 响应体按 JSON 对象解析成 `map[string]any`。

这意味着：

- 响应必须是合法 JSON
- 最稳妥的形式是 JSON object
- 不要返回纯文本、HTML 或结构不稳定的数组

### 4. 最好只返回一个业务结果字段

这是最重要的适配约束。

DPILOT 当前不会按响应字段名精确选取结果，而是从返回 JSON 对象中取第一个业务值作为 function 的返回值。

因此，下面这种响应是推荐的：

```json
{
  "result": "positive"
}
```

下面这种响应不推荐：

```json
{
  "score": 0.92,
  "label": "positive"
}
```

原因不是 N8N 不能这样返回，而是 DPILOT 当前只会消费其中一个值。多字段返回会让结果变得不确定。

### 5. 失败响应要清晰

如果 webhook 调用失败，或者 HTTP 状态码不是 2xx，DPILOT 会把这次 workflow 调用视为失败。

因此，建议：

- 成功路径统一返回 2xx 和稳定 JSON 对象
- 失败路径明确返回错误，不要返回看似成功但结构异常的内容
- 不要让不同分支返回完全不同的响应格式

## DPILOT 如何把返回值写回作业结果

在 DPILOT 看来，N8N workflow 的调用结果本质上也是一个函数返回值。

例如：

```yaml
projection: "id, title, n8n_analyze(content) as analysis"
```

这句配置表达的是：

- 当前行会整体作为 JSON 发送给 N8N webhook
- N8N 返回一个 JSON 对象
- DPILOT 从这个对象里取一个业务值
- 该值最终写入 `analysis` 字段

这里要特别注意：

- N8N 响应 JSON 的字段名，不会直接成为 sink 字段名
- sink 最终字段名由 `projection` 里的 `as analysis` 决定

## 如何设计一个适配 DPILOT 的 N8N workflow

可以按下面的方式来构建。

### 第一步：先确定 function 要返回什么

先决定这个 function 在 `projection` 中到底返回什么。

例如：

- 返回一个摘要字符串
- 返回一个分类结果
- 返回一个标签
- 返回一个结构化 JSON 字符串

如果你希望一次返回多个独立字段，那么它当前不适合直接作为 DPILOT function 使用。

### 第二步：用 webhook 作为入口节点

推荐让 workflow 以 webhook 为入口，并直接接收 JSON body。

推荐原则：

- webhook URL 稳定
- 输入字段名与源表字段名保持一致
- 下游节点直接从请求体中读取需要的字段

### 第三步：中间节点自由编排，但响应要统一收口

中间节点可以是：

- LLM 节点
- 代码节点
- 条件分支
- 数据转换节点
- 外部 HTTP 调用

这些都没有问题。DPILOT 不关心内部编排细节，只关心最终 HTTP 响应格式是否稳定。

### 第四步：在响应节点只返回一个业务字段

推荐最终响应为：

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

如果你确实需要更复杂结构，建议整体序列化成一个字符串字段返回，而不是拆成多个顶层字段。

## 一个推荐示例

假设你想把文章正文送入 N8N，得到一个分类结果，并写入目标表的 `category` 字段。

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
    platform: n8n
    appid: /webhook/770de220-aa38-4a76-a45a-1198f3ccf688
```

此时推荐的 N8N workflow 设计是：

1. Webhook 节点接收请求
2. 中间使用分析逻辑处理文章内容
3. 最终响应节点只返回一个字段，例如 `result`

最终响应示例：

```json
{
  "result": "体育"
}
```

DPILOT 会把这个单值写入 sink 的 `category` 字段。

## 一个常见反例

下面这种响应通常不适合作为 DPILOT function：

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

### 误区 1：以为 DPILOT 只会把函数参数对应字段传给 N8N

不是。DPILOT 传的是整条记录。

### 误区 2：以为 N8N 返回字段名会直接映射到 sink 字段

不是。sink 字段名由 `projection` 中的别名决定。

### 误区 3：以为可以稳定返回多个字段

当前不行。DPILOT 只适合消费单个业务返回值。

### 误区 4：以为 `appid` 在 N8N 场景下也是应用 ID

不是。这里实际写的是 webhook 路径。

## 与现有 workflow_functions 配置的关系

如果你只是想了解 `workflow_functions` 字段本身怎么写，先看：

- [工作流函数](../../guide/core-concepts/workflow-functions.md)
- [Job 配置文件参考](../features/job-structure.md)

如果你已经准备在 N8N 中搭一个能接入 DPILOT 的 workflow，那么本文就是对应的实现指南。

## 结论

对 DPILOT 来说，一个可接入的 N8N workflow 本质上应该像一个“整行 JSON 输入、单返回值输出”的函数。

最稳妥的设计方式是：

- 用 webhook 接收整条记录
- 按源数据字段名读取输入
- 统一返回一个稳定业务字段
- 在 `projection` 中用 `as xxx` 决定最终落库字段名

这样设计出来的 N8N workflow，才能稳定地作为 DPILOT 的 function 使用。
