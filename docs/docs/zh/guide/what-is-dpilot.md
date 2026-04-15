# 什么是 DPILOT

DPILOT 是一个面向团队使用、聚焦高并发与大吞吐量生产场景的 **AI 数据处理平台**。

它首先是一个 `source -> transforms -> sink` 的数据处理引擎；在此基础上，DPILOT 以 `Workflow as Function` 为核心能力，把 Dify、DPilot、N8N 等工作流封装成可以在作业中直接调用的函数，让数据同步、字段处理、AI 工作流调用、作业运行管理和团队治理落到同一条生产链路里。

它不是传统 ETL 工具的简单替代。DPILOT 更适合这样的任务：你既要处理数据库、Kafka 等来源的批量或持续数据，又希望以简单、稳定、易用的方式把 AI 工作流接入正式生产流程。

## 核心模型

DPILOT 的运行模型可以概括为三步：

1. 从 `source` 读取数据
2. 在 `transforms` 中完成字段映射、过滤和工作流函数调用
3. 将处理结果写入 `sink`

在这个模型里：

- `job.yaml` 是作业的描述单元
- `projection` 是处理核心，负责字段选择、覆盖和结果生成
- `workflow_functions` 负责把外部工作流注册成可在 `projection` 中调用的函数
- `platform` 可选 `dify`、`dpilot`、`n8n`

## Workflow as Function

DPILOT 的关键差异化能力，是把工作流变成可在数据处理中直接调用的函数。

这意味着你不需要额外写一层独立服务去逐条对接 AI 平台，而是可以直接在 `projection` 中调用工作流，把返回结果并入当前行数据，让 AI 能力像普通函数一样自然进入生产数据链路。

例如：

```yaml
transforms:
  - source_table: users.comments
    sink_table: ads.comments
    projection: "id, content, sentiment_analyze(content) as sentiment"
    incremental_field: id

workflow_functions:
  - name: sentiment_analyze
    platform: dify
    appid: your-dify-appid
```

当前支持三类执行平台：

- **Dify**：Dify 平台
- **DPilot**：DPILOT 内置的 Dify 工作流执行引擎
- **N8N**：N8N 平台

## 为什么还需要 DPILOT 引擎

DPILOT 不只是在作业里“转发调用”外部工作流平台，它还内置了自己的工作流执行引擎。

这个引擎专门面向执行 Dify 工作流而设计，不承担工作流开发平台的职责，因此更偏向生产运行侧：轻量、清晰、稳定，更适合作为高并发、大吞吐量数据处理链路中的执行组件。

## 适合从哪些场景开始理解

如果你想判断 DPILOT 是否适合自己当前的任务，可以从这几类场景入手：

- [跨库数据同步与结构化处理](../user-manual/cases/data-sync.md)：先把跨库同步、字段映射和过滤整理跑通
- [AI 工作流增强处理](../user-manual/cases/ai-enhanced-processing.md)：把文章、新闻、评论等批量数据接入 AI 工作流处理
- [批处理与持续运行作业](../user-manual/cases/batch-and-incremental-jobs.md)：处理增量任务、持续作业和历史大表
- [团队协作与平台治理](../user-manual/cases/team-collaboration-governance.md)：在同一平台里做团队隔离和配置治理

如果你想进一步理解执行平台、作业和数据流的关系，建议继续阅读：

- [工作流执行引擎](./core-concepts/workflow-engine.md)
- [工作流函数](./core-concepts/workflow-functions.md)
- [作业](./core-concepts/job.md)
- [数据流向](./core-concepts/data-flow.md)

## 下一步

- 想先把系统跑起来：看 [部署安装](./getting-started.md)
- 想直接跑一个完整示例：看 [快速实战示例](./quick-example.md)
- 想继续深入使用：看 [用户手册](../user-manual/introduction.md)
