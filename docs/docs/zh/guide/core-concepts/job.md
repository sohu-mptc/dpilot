# 作业

Job 是 DPILOT 的核心概念之一，它是用户提交的数据处理作业定义。

在 DPILOT 中，Job 的形式是一份 `yaml` 文件，通常就是 `job.yaml`。它不只描述数据同步，还统一描述数据来源、目标端、字段处理逻辑以及工作流函数接入方式，是整条生产数据链路的配置载体。

## Job 结构（YAML）

```yaml
# 数据源配置（数据来源）
source:
  type: mysql                # 数据源类型: mysql/postgres/doris
  ip: 10.23.192.124          # 数据库地址
  port: 3307                 # 数据库端口
  username: dpilot           # 用户名
  password: dpilot123        # 密码

# 目标端配置（数据写入目的地）
sink:
  type: postgres             # 目标端类型: mysql/postgres/doris
  ip: 10.23.192.124          # 数据库地址
  port: 5433                 # 数据库端口
  username: dpilot           # 用户名
  password: dpilot123        # 密码

# 数据转换规则（可以配置多个 transform）
transforms:
  - source_table: users.scores_demo1       # 源表名
    sink_table: users.scores_demo1         # 目标表名
    projection: "*, dpilot_add_score(score) as dpilot_score, n8n_process_score(score) as n8n_score"
    incremental_field: id                  # 增量同步字段（可选）
    incremental_order: ASC                 # 增量排序方式
    description: "示例转换1: 使用 dpilot 和 n8n 工作流处理分数"
  - source_table: users.scores_demo2       # 源表名
    sink_table: users.scores_demo2         # 目标表名
    projection: "*, dify_analyze_content(content) as content_analysis"
    incremental_field: id                  # 增量同步字段（可选）
    incremental_order: ASC                 # 增量排序方式
    description: "示例转换2: 使用 dify 工作流分析文本内容"

# 工作流函数配置：示例中接入三种平台
workflow_functions:
  - name: dpilot_add_score                 # 函数名，在 projection 中引用
    platform: dpilot                       # 平台类型: dpilot
    appid: df5edd35-956d-4c50-920f-61cd1cc144d0  # DPILOT 工作流 AppID
  - name: dify_analyze_content             # 函数名，在 projection 中引用
    platform: dify                         # 平台类型: dify
    appid: 689d8250-c92f-4cec-9baa-7b761091a272  # Dify 应用 AppID
  - name: n8n_process_score                # 函数名，在 projection 中引用
    platform: n8n                          # 平台类型: n8n
    appid: /webhook/e780e1c5-6aba-42b8-a0cd-e6ea7612f8b2  # N8N Webhook 路径
```

- `workflow_functions` 中可以定义多组工作流函数，并可来自多个平台
- `transforms` 中可以定义多组 `transform`，其中的 `projection` 可直接使用这些工作流函数
- `transform.source_table` 是 `source` 数据源中的表；若其值为 `users.scores_demo1`，则 `users` 是数据库名，`scores_demo1` 是表名
- `transform.sink_table` 是 `sink` 数据源中的表；若其值为 `users.scores_demo1`，则 `users` 是数据库名，`scores_demo1` 是表名

对 DPILOT 来说，Job 的价值不只是“把任务写出来”，而是用统一作业模型把分散在 SQL、脚本和接口调用里的逻辑收束到同一份配置中。这也是它能够同时承接大数据处理、AI 工作流接入和生产运行管理的基础。
