# 核心概念

如果你已经完成部署，或者已经跑通了第一个示例，接下来最值得理解的就是 DPILOT 的核心概念。

这些概念回答的是几个更底层的问题：

- DPILOT 为什么既能调用 Dify / N8N，又有自己的执行引擎
- 工作流为什么能像函数一样在作业中被调用
- 一个 `job.yaml` 到底描述了什么
- 一条数据从源表到目标表的处理链路是怎样组成的

这些概念合在一起，对应的正是 DPILOT 的核心定位：面向高并发、大吞吐量生产场景，把大数据处理与 AI 工作流接入统一到同一条生产链路中。

建议按下面顺序阅读：

1. [工作流执行引擎](./core-concepts/workflow-engine.md)
2. [工作流函数](./core-concepts/workflow-functions.md)
3. [作业](./core-concepts/job.md)
4. [数据流向](./core-concepts/data-flow.md)

如果你已经明确要接入某个平台的工作流，而不是只看原理，可以继续看集成指南：

- [构建可适配 DPILOT 的 Dify Workflow](../user-manual/build-ai-workflows/dify-workflow.md)

## 这组概念分别解决什么问题

### 工作流执行引擎

解释 Dify、DPILOT、N8N 三类执行平台之间的关系，以及为什么 DPILOT 内置了自己的执行引擎来支撑生产运行。

### 工作流函数

解释 `Workflow as Function` 的核心设计：为什么工作流可以像 UDF 一样在 `projection` 中被调用，并直接进入数据处理链路。

### 作业

解释 `job.yaml` 的基本结构，包括 `source`、`sink`、`transforms` 和 `workflow_functions` 这些关键部分。

### 数据流向

解释一条数据如何从源端被读取、在 `projection` 中处理，再写入目标端，以及 AI 工作流如何在其中参与处理。

## 读完之后你应该能回答

- 什么时候应该使用 `dify`、`dpilot`、`n8n`
- 为什么 `projection` 是作业配置的核心
- `job.yaml` 在 DPILOT 中扮演什么角色
- DPILOT 的处理流程为什么既像数据同步，又像可编排的数据处理链路
- 为什么它更适合高并发、大吞吐量的生产任务，而不是一次性脚本

## 下一步

- 如果你还没部署系统：先看 [部署安装](./getting-started.md)
- 如果你还没跑第一个示例：先看 [快速实战示例](./quick-example.md)
- 如果你已经准备开始写作业：继续看 [Job 配置文件参考](../user-manual/features/job-structure.md)
