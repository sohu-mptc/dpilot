---
layout: home
hero:
  name: DPILOT
  text: AI 数据处理平台
  tagline: 一个面向高并发、大吞吐量生产场景的AI数据处理平台
  actions:
    - theme: brand
      text: 快速开始
      link: /zh/guide/getting-started
    - theme: alt
      text: 查看示例
      link: /zh/guide/quick-example
    - theme: alt
      text: GitHub
      link: https://github.com/sohu-mptc/dpilot
features:
  - title: 统一数据处理链路
    details: 用一个 job.yaml 统一定义 source、transforms 和 sink，把数据读取、字段处理、过滤和结果落库收束到同一份作业配置里。
  - title: Workflow as Function
    details: 将 Dify、DPilot、N8N 工作流封装成可在 projection 中直接调用的函数，让 AI 能力像普通函数一样进入生产数据链路。
  - title: 批处理与持续增量
    details: 通过 incremental_field 和 rownum_order_field 适配持续增量任务与历史大表批处理任务，支撑高并发、大吞吐量场景下的稳定运行。
  - title: 可视化作业管理
    details: 通过 Web Portal 创建、启动、停止和跟踪作业，查看整体进度、分区进度、成功数和失败数。
  - title: 平台配置与治理
    details: 统一维护 Dify、DPilot、N8N 连接配置，减少业务作业里重复填写平台接入信息。
  - title: 团队协作隔离
    details: 基于团队上下文隔离作业视图，支持用户、团队、平台配置的统一治理，适合团队级使用。
---

## 什么是 DPILOT

DPILOT 是一个面向团队使用的 AI 数据处理平台，它将数据同步、字段处理、AI 工作流调用、作业运行管理和团队治理整合进同一条生产链路，并具备面向生产场景的高并发与大吞吐量处理能力。DPILOT 的定位如下：
- DPILOT 的核心价值，是将 AI 工作流稳定纳入生产级数据处理链路
- 它解决的是数据同步、AI 调用、运行管理和团队治理彼此分散的问题
- 它不仅关注功能编排，也强调在高并发、大吞吐量场景下的稳定运行与可控执行
- 它适合团队级、生产型任务，而不是一次性脚本场景
- 项目已经具备“能配置、能运行、能跟踪、能治理”的基本平台形态

## 项目定位

DPILOT 是一个面向高并发、大吞吐量生产场景的数据处理平台，它以 Workflow as Function 的形式，把AI工作流与大数据处理统一到易用、稳定的生产链路中。

### 适合的任务类型

它适合这样的任务：
- 从数据库、Kafka中批量且持续读取数据
- 在数据处理中做字段映射、过滤、字段的复杂处理等操作
- 把 Dify、N8N 等 AI 工作流稳定接入数据处理链路
- 通过 Web 控制台统一管理作业、配置和团队协作边界

### 项目解决什么问题

很多团队在从试验走向生产时，会同时遇到几类问题：
- 跨库同步、字段转换、过滤逻辑散落在 SQL、脚本和临时任务里，链路不统一
- AI 工作流已经在 Dify 或 N8N 中存在，但很难稳定接入批量数据流程
- 大表处理、增量任务、持续运行任务缺少明确的执行机制和进度可视化
- 多团队共用一套平台时，作业隔离、账号管理和平台配置治理容易失控

DPILOT 的价值，就是把这些原本分散的问题，收束到统一的作业模型和统一的管理入口中。

## 它如何工作

DPILOT 的运行模型可以概括为三步：

1. 从 `source` 读取数据
2. 在 `transforms` 中完成字段映射、过滤和工作流函数调用
3. 将处理结果写入 `sink`

在这个过程中：

- `job.yaml` 是作业的描述单元
- `projection` 是处理核心，负责字段选择、覆盖和结果生成
- `workflow_functions` 负责把外部工作流注册成可以在作业中调用的函数
- `platform` 可选 `dify`、`dpilot`、`n8n`

本项目最大的特色： DPILOT 通过 Workflow as Function，将 AI 工作流封装为可在数据处理中直接调用的普通函数，让 AI 能力以更简单、稳定、易用的方式融入正式生产流程。

这意味着外部工作流不再只是一个独立系统，而是可以像类 SQL 函数一样，直接在数据处理过程中被调用。例如在同步评论数据时，直接对 content 字段执行情感分析、分类、审核或摘要生成，并把结果写回目标表。

### job.yaml 示例
```yaml
source:
  type: mysql
  ip: 10.23.192.124
  port: 3307
  username: dpilot
  password: dpilot123

sink:
  type: postgres
  ip: 10.23.192.124
  port: 5433
  username: dpilot
  password: dpilot123

transforms:
  - source_table: users.scores
    sink_table: users.scores
    projection: "*, analyze_score(score) as score_analysis"
    incremental_field: id
    incremental_order: ASC

workflow_functions:
  - name: analyze_score
    platform: dify
    appid: your-dify-appid
```

这份配置表达的是：从 MySQL 读取 `users.scores`，在同步过程中像调用普通函数一样执行 `analyze_score(score)`，并把结果写入 PostgreSQL。

### workflow_functions 示例
```yaml
# 使用 dify 引擎, 执行 Dify 平台的工作流,
# appId 是 303025cc-a1d1-4f13-a38e-41876d85fb21
- name: math_add
  platform: dify
  appid: 303025cc-a1d1-4f13-a38e-41876d85fb21

# 使用 dpilot 内置工作流引擎, 执行 Dify 平台的工作流,
# appId 是 303025cc-a1d1-4f13-a38e-41876d85fb21
- name: math_add
  platform: dpilot
  appid: 303025cc-a1d1-4f13-a38e-41876d85fb21

# 使用 N8N 引擎, 执行 N8N 平台的工作流
- name: math_add
  platform: n8n
  appid: /webhook/24920f3c-7304-4d48-bdbf-5816db5e3904
```

### transform 示例
```yaml
  - source_table: users.scores_demo1
    sink_table: users.scores_demo1
    projection: "*, math_add(score) as score"
    incremental_field: id
    incremental_order: ASC

  - source_table: users.scores_demo2
    sink_table: users.scores_demo2
    projection: "name, score, math_add(score) as score"
    incremental_field: id
    incremental_order: ASC
```

## 项目意义
### 让 AI 在生产数据链路中稳定运行，适配高并发、大吞吐量数据处理
很多团队并不缺 AI 工作流，缺的是一种能够真正进入生产数据链路、同时适配高并发、大吞吐处理的接入方式。DPILOT 通过 Workflow as Function，将 AI 工作流封装为可在数据处理中直接调用的普通函数，让 AI 能力以更简单、稳定、易用的方式融入正式生产流程。

### 用统一作业模型收束分散处理逻辑
DPILOT 通过一份 job.yaml 统一描述数据源、目标端、转换规则和工作流函数，将原本分散在 SQL、脚本和接口调用中的处理逻辑收束到同一作业模型中。这样不仅降低了链路复杂度，也让数据处理任务更易配置、复用、维护和治理。

### 具备面向生产运行的可控能力
DPILOT 不是“能跑起来就行”的临时工具，而是面向正式生产任务设计的数据处理平台。它明确区分作业配置与作业启动，支持增量处理、批处理、并发控制和运行跟踪，使任务执行边界更清晰、过程更可控，更符合生产环境对稳定性和管理性的要求。

### 支持团队级协作与平台治理
DPILOT 提供用户管理、团队管理、平台配置管理和作业隔离等能力，能够支撑从个人试用到多团队共享平台的平滑过渡。相比只面向个人或单任务的工具，它更适合在团队协作、权限边界清晰和统一治理要求较高的场景中长期使用。

## 典型场景

你可以从下面四类场景理解 DPILOT：

- [跨库数据同步与结构化处理](./user-manual/cases/data-sync.md)：适合从 MySQL、PostgreSQL、Doris 等数据库中批量或持续读取数据，完成字段映射、过滤整理和结构化结果落库
- [AI 工作流增强的内容处理](./user-manual/cases/ai-enhanced-processing.md)：适合将 Dify、N8N 等 AI 工作流接入批量数据处理，对文章、新闻、评论等内容做标注、提取、分析和生成
- [批处理与持续增量作业](./user-manual/cases/batch-and-incremental-jobs.md)：适合处理历史大表、增量数据和长期运行任务，支撑高并发、大吞吐量场景下的稳定执行
- [团队协作与平台治理](./user-manual/cases/team-collaboration-governance.md)：适合同一平台服务多个业务组，由管理员统一维护平台配置，团队成员按团队边界管理各自作业

## 快速开始

如果你想先把系统跑起来，推荐使用 Docker Compose：

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
cp .env.example .env
docker build -f docker/server/Dockerfile -t dpilot-server:latest .
docker build -f docker/web/Dockerfile -t dpilot-web:latest .
docker compose -f docker/docker-compose.yaml up -d
```

启动后可以访问：

- Web Portal: `http://localhost:3000`
- API: `http://localhost:10030`
- 默认账号: `admin / admin123`

完整安装方式、Service 部署和源码运行方式见：

- [部署安装](./guide/getting-started.md)
- [用户手册 / 安装部署](./user-manual/installation.md)

## 为什么首页之后应该继续往下读

首页只回答三个问题：它是什么、解决什么问题、你该从哪里开始。真正上手 DPILOT，还需要继续往下看。

如果你现在的目标是：

- 先部署体验一次：看 [部署安装](./guide/getting-started.md)
- 理解项目定位和核心概念：看 [什么是 DPILOT](./guide/what-is-dpilot.md) 和 [核心概念](./guide/core-concepts.md)
- 跑通第一个作业：看 [快速实战示例](./guide/quick-example.md)
- 编写和校验作业配置：看 [Job 配置文件参考](./user-manual/features/job-structure.md)
- 理解批处理、增量和并发机制：看 [作业运行原理](./user-manual/features/job-running-principles.md)
- 配置 Dify、DPilot、N8N 平台连接：看 [平台配置](./user-manual/features/platform-config.md)
- 通过接口管理作业和查看进度：看 [作业 API 概览](./api-reference/jobs/overview.md)

## 下一步

- 从 [快速开始](./guide/getting-started.md) 部署一套可运行环境
- 从 [快速实战示例](./guide/quick-example.md) 跑通第一个作业
- 从 [用户手册](./user-manual/introduction.md) 深入了解作业、平台配置和团队治理
- 从 [API 参考](./api-reference/jobs/overview.md) 对接作业管理与进度查询接口
