# 构建可适配 DPILOT 的 DPilot 工作流

这里先澄清一个容易混淆的概念：

- `DPilot workflow` 不是一套独立于 Dify 的新工作流协议
- 当前由 DPILOT 引擎执行的这类 workflow，本质上就是 **Dify workflow**
- 因此，构建 Dify workflow 的方法，完整适用于构建可被 DPILOT 调用的 `DPilot workflow`

如果你已经读过 [构建可适配 DPILOT 的 Dify 工作流](./dify-workflow.md)，那么本文可以理解为对那篇文档在 `DPilot workflow` 语境下的重新说明。

## 什么是这里说的 DPilot workflow

在用户手册里提到的 `DPilot workflow`，强调的是“这个工作流由 DPILOT 作业系统接入并执行”，而不是强调“它采用了不同于 Dify 的工作流定义方式”。

换句话说：

- 工作流的编排仍然在 Dify 中完成
- 工作流的输入变量、节点编排、结束输出仍然遵循 Dify 的能力模型
- DPILOT 只是把这个 Dify workflow 注册成 `projection` 中可调用的函数

因此，`DPilot workflow` 和 “可接入 DPILOT 的 Dify workflow” 在实现约束上是一回事。

## 结论先说清楚

由 DPILOT 引擎执行的 Dify workflow，与由 Dify 引擎执行的 Dify workflow，在工作流设计层面没有区别。

也就是说，下面这些结论完全成立：

1. 输入仍然来自 Dify workflow 的 `inputs`
2. DPILOT 仍然通过 Dify 的 `/v1/workflows/run` 接口发起调用
3. 最终结果仍然从 `workflow_finished.data.outputs` 读取
4. 为了稳定适配 DPILOT，workflow 末端仍然应该只输出一个业务结果字段
5. `projection` 里的 `as xxx` 仍然决定最终写入 sink 的字段名

所以，构建 `DPilot workflow` 时，不需要重新学习一套新的工作流设计规则，直接遵循 Dify workflow 的适配规范即可。

## 构建方式与 Dify workflow 完全一致

设计一个可被 DPILOT 调用的 `DPilot workflow` 时，仍然建议按下面的方式构建。

### 1. 先确定这个函数要返回什么

先明确它在 `projection` 中是一个什么函数返回值，例如：

- 一个分类标签
- 一个摘要字符串
- 一个情感结果
- 一个序列化后的结构化 JSON 字符串

如果你希望它一次返回多个彼此独立的顶层字段，那么它仍然不适合作为当前 DPILOT function 的直接返回结果。

### 2. 按源表字段设计 Start 输入变量

DPILOT 会把当前行数据整体放入 Dify 请求体中的 `inputs`。

因此，`DPilot workflow` 的输入设计原则与 Dify workflow 完全相同：

- Start 节点变量名尽量和源表字段名一致
- 工作流内部直接从这些输入变量读取业务字段
- 不依赖额外的手工参数拼装

### 3. 中间节点可以自由编排

中间链路仍然可以自由使用 Dify 的各种能力，例如：

- LLM 节点
- 代码节点
- 条件分支
- 模板转换
- 变量聚合

DPILOT 不关心中间过程如何实现，它只关心最终输出契约是否稳定。

### 4. 末端统一收口为单值输出

这条约束也与 Dify workflow 完全一致。

推荐最终输出：

```json
{
  "result": "体育"
}
```

不推荐输出多个业务字段：

```json
{
  "category": "体育",
  "score": 0.92,
  "reason": "文章主要讨论比赛结果"
}
```

原因不是工作流不能这样设计，而是 DPILOT 当前只会从最终 `outputs` 中取一个业务值，多字段输出会让结果变得不确定。

## 在 DPILOT 中如何接入

当你把一个 Dify workflow 当作 `DPilot workflow` 使用时，配置方式和 Dify工作流函数基本一致(除了 platform 要配置成 dpilot)：
**注意:** 使用 DPilot 引擎执行 Dify 工作流时，需要把 platform 改成 **dpilot**

```yaml
workflow_functions:
  - name: article_category
    platform: dpilot
    appid: your-dify-appid
```

然后在 `projection` 中调用它：

```yaml
projection: "id, title, content, article_category(content) as category"
```

它表达的含义与 [构建可适配 DPILOT 的 Dify 工作流](./dify-workflow.md) 中完全一致：

- 当前行数据会整体传给 Dify workflow
- workflow 最终返回一个业务值
- 这个业务值会写入 `category` 字段

这里需要再次强调：

- `article_category(content)` 中的 `content` 用来声明函数依赖的源字段
- Dify workflow 实际接收到的是当前行整条数据，而不只是 `content`
- 最终落库字段名由 `as category` 决定，而不是由 Dify `outputs` 里的字段名决定

## 一个推荐示例

假设你希望把文章正文送入工作流做分类，并把分类结果写入目标表。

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
    platform: dpilot
    appid: your-dify-appid
```

此时推荐的 `DPilot workflow` 设计方式其实就是标准的 Dify workflow 设计方式：

1. Start 节点接收 `content` 等源表字段
2. 中间使用 LLM 或其他节点完成分类
3. End 节点只输出一个字段，例如 `result`

最终输出示例：

```json
{
  "result": "体育"
}
```

DPILOT 会把这个单值写入 sink 的 `category` 字段。

## 实际使用建议

如果你要构建 `DPilot workflow`，最稳妥的做法不是单独参考本文，而是直接把它当成 Dify workflow 来设计，并完整遵循 Dify workflow 的适配约束。

建议优先阅读：

- [构建可适配 DPILOT 的 Dify 工作流](./dify-workflow.md)

可以直接复用的核心结论是：

- 输入变量设计方式完全一致
- 工作流内部编排方式完全一致
- 末端输出约束完全一致
- DPILOT 的回填逻辑完全一致

因此，凡是“适配 DPILOT 的 Dify workflow”的设计规则，也都等价适用于这里的 `DPilot workflow`。
