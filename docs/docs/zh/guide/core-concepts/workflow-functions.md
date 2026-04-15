# 工作流函数

工作流函数是 DPILOT 最重要的设计理念之一，也是 `Workflow as Function` 的具体体现。

DPILOT 支持以类 SQL 的方式在 `source` 和 `sink` 之间处理数据。在这个过程中，工作流不再只是链路外部的接口调用，而是可以像普通函数一样直接写进 `projection`，参与字段处理、分析、生成和结构化加工。

这意味着企业在处理文章、新闻、评论、业务记录等批量数据时，可以把 AI 工作流自然接进生产数据链路，而不需要额外拆出一层独立服务去逐条调用。

## 支持的平台

用户可以在作业中使用 `dify`、`dpilot`、`n8n` 中任意多个工作流函数，灵活组合不同平台能力。

| 平台 | 说明                               |
|------|----------------------------------|
| `dify` | 使用 Dify 工作流执行引擎，执行 Dify 平台的工作流 |
| `dpilot` | 使用 DPILOT 工作流执行引擎，执行 Dify 平台的工作流 |
| `n8n` | 使用 N8N 工作流执行引擎，执行 N8N 平台工作流 |

## 配置示例

```yaml
transforms:
  - source_table: users.scores
    sink_table: users.scores
    projection: "*, math_add(score) as score"

workflow_functions:
  - name: math_add
    platform: dify
    appid: 303025cc-a1d1-4f13-a38e-41876d85fb21
```

- Dify 平台有一个工作流，appId 是 `303025cc-a1d1-4f13-a38e-41876d85fb21`
- 该工作流会作为函数 `math_add` 在 `projection` 中被调用
- 执行时，它会像普通函数一样参与当前数据处理过程
- 当前示例中，它由 Dify 工作流执行引擎执行

例如，你可以对抓取入库的文章内容调用分类、摘要、情感分析或关键词提取工作流，再把结果直接写入目标表中的新字段。

如果你准备把 Dify workflow 真正接入 DPILOT，建议继续阅读：

- [构建可适配 DPILOT 的 Dify Workflow](../../user-manual/build-ai-workflows/dify-workflow.md)

## 切换平台

只需修改 `platform` 字段即可切换工作流平台，无需改动 `projection` 中的数据处理逻辑：

```yaml
# 使用 Dify 工作流执行引擎执行 Dify 平台工作流
- name: math_add
  platform: dify
  appid: 303025cc-a1d1-4f13-a38e-41876d85fb21

# 使用 DPILOT 工作流执行引擎执行 Dify 平台工作流
- name: math_add
  platform: dpilot
  appid: 303025cc-a1d1-4f13-a38e-41876d85fb21

# 使用 N8N 工作流执行引擎执行 N8N 平台工作流
- name: math_add
  platform: n8n
  appid: /webhook/24920f3c-7304-4d48-bdbf-5816db5e3904
```

这种设计的价值在于，AI 工作流的接入方式被统一成了函数调用。对使用者来说，重点不再是如何拼接复杂接口，而是如何在同一份作业配置中组织数据处理逻辑。这也是 DPILOT 能够把大数据处理与 AI 工作流接入统一到同一条生产链路中的关键原因。
