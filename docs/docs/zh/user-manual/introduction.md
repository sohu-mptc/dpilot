# 简介

本手册关注的是“如何把 DPILOT 用起来”。

如果首页回答的是“DPILOT 是什么”，那么这里回答的是另外一组更接近落地的问题：

- 系统怎么部署和配置
- 什么场景适合用 DPILOT
- 如何接入 Dify、DPilot、N8N 等平台能力
- 如何编写 `job.yaml`，把大数据处理与 AI 工作流接到同一条链路里并跑起来
- 如何在团队环境中做账号管理、团队管理和作业隔离

## 这部分文档怎么读

“用户手册”按从上手到落地的顺序组织成 4 组内容：

### 1. 开始使用

- [安装部署](./installation.md)：先把系统跑起来
- [配置指南](./configuration.md)：再把运行配置补齐

### 2. 按任务理解

- [用户场景总览](./cases/overview.md)：先判断自己属于哪类任务
- [跨库数据同步与结构化处理](./cases/data-sync.md)：从最基础的跨库同步开始
- [AI 工作流增强处理](./cases/ai-enhanced-processing.md)：理解 Workflow as Function 如何让 AI 工作流进入数据处理链路
- [批处理与持续运行作业](./cases/batch-and-incremental-jobs.md)：理解持续运行、大表处理和高并发执行能力
- [团队协作与平台治理](./cases/team-collaboration-governance.md)：理解多人协作与治理边界

### 3. 核心操作

- [平台配置](./features/platform-config.md)：接入 Dify、DPilot、N8N
- [Job 配置文件](./features/job-structure.md)：编写 `job.yaml`
- [作业管理](./features/job-management.md)：在控制台中创建、启动、跟踪作业
- [作业运行原理](./features/job-running-principles.md)：理解增量、批处理和并发机制

### 4. 组织与权限

- [团队管理](./features/team-management.md)
- [用户管理](./features/user-management.md)
- [作业隔离](./features/job-isolation.md)

## 推荐阅读路径

如果你现在的目标是：

### 先跑通一个环境

按下面顺序阅读：

1. [安装部署](./installation.md)
2. [配置指南](./configuration.md)
3. [平台配置](./features/platform-config.md)

### 先写出第一个作业

按下面顺序阅读：

1. [跨库数据同步与结构化处理](./cases/data-sync.md)
2. [Job 配置文件](./features/job-structure.md)
3. [作业管理](./features/job-management.md)

### 把 AI 工作流接进数据链路

按下面顺序阅读：

1. [AI 工作流增强处理](./cases/ai-enhanced-processing.md)
2. [平台配置](./features/platform-config.md)
3. [Job 配置文件](./features/job-structure.md)

### 在团队环境中使用

按下面顺序阅读：

1. [团队协作与平台治理](./cases/team-collaboration-governance.md)
2. [团队管理](./features/team-management.md)
3. [用户管理](./features/user-management.md)
4. [作业隔离](./features/job-isolation.md)

## 适合谁阅读

这份手册主要适合下面三类人：

- 想把 DPILOT 部署起来并实际运行作业的人
- 想把 AI 工作流接入数据处理链路的人
- 想在团队环境中管理作业、用户和平台配置，并支撑生产任务运行的人

## 遇到问题先看哪里

- 想先补产品认知：看 [什么是 DPILOT](../guide/what-is-dpilot.md)
- 想补概念：看 [核心概念](../guide/core-concepts.md)
- 想先看一个最短路径示例：看 [快速示例](../guide/quick-example.md)
- 想判断自己适合哪类任务：看 [用户场景总览](./cases/overview.md)
- 想反馈问题：提交 [Issue](https://github.com/sohu-mptc/dpilot/issues)
