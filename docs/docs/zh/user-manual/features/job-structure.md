# Job 配置文件 (job.yaml) 参考指南

## 概述

`job.yaml` 是 DPilot 中作业的描述文件。<br/>
它完整描述了一个数据处理任务的所有信息，包括:
- 数据源连接信息
- 目标端连接信息
- 数据转换规则
- 工作流函数
 
通过 job.yaml，您可以轻松定义从数据抽取、转换到加载的全流程数据处理任务。

---

## 整体结构

一个完整的 job.yaml 包含以下字段：

```yaml
# 数据源配置（数据来源）
source:
  type: mysql                # 数据源类型
  ip: 10.23.192.124          # 数据库地址
  port: 3307                 # 数据库端口
  username: dpilot           # 用户名
  password: dpilot123        # 密码

# 目标端配置（数据写入目的地）
sink:
  type: postgres             # 目标端类型
  ip: 10.23.192.124          # 数据库地址
  port: 5433                 # 数据库端口
  username: dpilot           # 用户名
  password: dpilot123        # 密码

# 数据转换规则（可配置多个转换任务）
transforms:
  - source_table: users.scores_demo1       # 源表名 (格式: database.table)
    sink_table: users.scores_demo1         # 目标表名 (格式: database.table)
    projection: "*, calculate_score(score) as normalized_score"  # 字段映射和函数调用
    filter: "score > 60"                   # 数据过滤条件 (可选)
    incremental_field: id                  # 增量同步字段 (可选)
    incremental_order: ASC                 # 增量排序方式 (可选)
    rownum_order_field: uuid               # 分页排序字段 (可选)
    description: "用户分数标准化处理"        # 转换描述 (可选)

# 工作流函数配置（将工作流封装为可调用函数）
workflow_functions:
  - name: calculate_score                 # 函数名（在 projection 中引用）
    platform: dify                       # 工作流平台类型
    appid: df5edd35-956d-4c50-920f-61cd1cc144d0  # 工作流 AppID
```

---

## 字段详细说明

### 1. source（数据源配置）【必填】

定义数据来源的数据库连接信息。

| 字段名 | 类型 | 是否必填 | 说明 | 有效值 |
|-------|------|----------|------|--------|
| `type` | string | 是 | 数据库类型 | `mysql`、`postgres`、`doris` |
| `ip` | string | 是 | 数据库服务器地址 | 合法 IP 地址 |
| `port` | integer | 是 | 数据库服务端口 | 1-65535 之间的整数 |
| `username` | string | 是 | 数据库登录用户名 | 非空字符串 |
| `password` | string | 是 | 数据库登录密码 | 非空字符串 |

### 2. sink（目标端配置）【必填】

定义数据写入目的地的数据库连接信息，结构与 `source` 完全相同。

| 字段名 | 类型 | 是否必填 | 说明 | 有效值 |
|-------|------|----------|------|--------|
| `type` | string | 是 | 数据库类型 | `mysql`、`postgres`、`doris` |
| `ip` | string | 是 | 数据库服务器地址 | 合法 IP 地址 |
| `port` | integer | 是 | 数据库服务端口 | 1-65535 之间的整数 |
| `username` | string | 是 | 数据库登录用户名 | 非空字符串 |
| `password` | string | 是 | 数据库登录密码 | 非空字符串 |

### 3. transforms（数据转换规则）【必填，至少一个】

定义数据从源表到目标表的转换和映射规则，支持配置多个转换任务。<br/>
transform 有两种格式: 源表带单调递增字段的，以及源表不带单调递增字段的

#### 3.1 源表带单调递增字段
如果源表带单调递增字段，需要在 incremental_field 和 incremental_order 配置单调递增字段

| 字段名                 | 类型 | 是否必填 | 说明                                                  |
|---------------------|------|------|-----------------------------------------------------|
| `source_table`      | string | 是    | 源数据库中的表名，格式为 `database.table`                       |
| `sink_table`        | string | 是    | 目标数据库中的表名，格式为 `database.table`                        |
| `projection`        | string | 是    | 字段映射规则，支持直接选择字段、通配符和函数调用                            |
| `filter`            | string | 否    | 从 source_table 中导出数据时的过滤条件                          |
| `incremental_field` | string | 是    | 增量同步字段，必须是单调递增的字段（如 id、create_time），用于增量同步时定位上次同步位置 |
| `incremental_order` | string | 是    | 增量排序方式，默认值为 `ASC`，可选值为 `ASC`（升序）或 `DESC`（降序）        |
| `description`       | string | 否    | 此 transform 的描述                                     |

#### 3.2 源表不带单调递增字段
如果源表不带单调递增字段, 则需要配置源表中的一个候选键。<br/>
候选键:  能唯一标识记录的字段/字段组合

| 字段名 | 类型 | 是否必填 | 说明                            |
|-------|------|------|-------------------------------|
| `source_table` | string | 是    | 源数据库中的表名，格式为 `database.table` |
| `sink_table` | string | 是    | 目标数据库中的表名，格式为 `database.table`  |
| `projection` | string | 是    | 字段映射规则，支持直接选择字段、通配符和函数调用      |
| `filter`            | string | 否    | 从 source_table 中导出数据时的过滤条件    |
| `rownum_order_field` | string | 是    | 候选键, 能唯一标识记录的字段/字段组合          |
| `description` | string | 否    | 此 transform 的描述               |

#### 3.3 projection 格式示例

projection 字段支持多种灵活的写法：

```yaml
# 1. 选择指定字段
projection: "id, name, email, score"

# 2. 选择所有字段并新增计算字段
projection: "*, calculate_score(score) as normalized_score"

# 3. 多个函数调用
projection: "name, math_add(score) as score, multiply_by_two(score) as double_score"
```

projection 的覆盖规则: 函数转换后的字段，会覆盖前面的字段<br/>
```
例1: "id, name, score, calc_score(score) as score"
calc_score函数计算出来的 score 会覆盖前面从源表读取的 score 值

例2: "id, name, score, calc_score(score) as score2"
calc_score函数计算出来的 score2 会添加到结果中，和源表直接读取的 score 并存
```

### 4. workflow_functions（工作流函数）【可选】

定义可在 projection 中调用的工作流函数，支持 DPilot、Dify 和 N8N 三种平台的工作流。

| 字段名 | 类型 | 是否必填 | 说明 | 有效值 |
|-------|------|----------|------|--------|
| `name` | string | 是 | 函数名称，需要与 projection 中调用的函数名一致 | 由字母、数字、下划线组成 |
| `platform` | string | 是 | 工作流所属平台 | `dpilot`、`dify`、`n8n` |
| `appid` | string | 是 | 工作流的唯一标识 | DPilot/Dify 为 AppID，N8N 为 Webhook 路径 |

---

## 校验规则

DPilot 在保存和执行作业前会对 job.yaml 进行严格校验，确保配置正确：

1. **YAML 格式校验**：必须是合法的 YAML 格式
2. **必填字段校验**：source、sink 和至少一个 transform 必须存在
3. **数据源校验**：
   - 数据库类型必须是 mysql、postgres 或 doris
   - IP 地址必须合法
   - 端口必须在 1-65535 范围内
   - 用户名和密码不能为空
4. **连接性校验**：系统会尝试建立 TCP 连接测试数据源和目标端是否可达（超时时间 5 秒）
5. **转换规则校验**：
   - 源表和目标表名不能为空
   - projection 不能为空
   - 字段名只能包含字母、数字和下划线
6. **函数校验**：
   - projection 中使用的所有函数必须在 workflow_functions 中定义
   - 函数名和平台类型必须合法
7. **SQL 标识符校验**：表名和字段名必须符合 SQL 标识符规范

---

## 完整示例

### 示例 1：跨库数据同步与结构化处理作业

最简单的同步场景，不使用任何函数，直接同步数据：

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
  - source_table: users.students
    sink_table: users.students_backup
    projection: "id, name, age, class, score"
    incremental_field: id
    description: "学生表全量备份"
```

### 示例 2：带 Dify 工作流函数的作业

调用 Dify 平台的工作流函数处理数据：

```yaml
source:
  type: postgres
  ip: 10.23.192.124
  port: 5433
  username: dpilot
  password: dpilot123

sink:
  type: doris
  ip: 10.23.250.85
  port: 9030
  username: mediaai_rw
  password: aiKimFPw1Qz1RTJw

transforms:
  - source_table: users.exam_scores
    sink_table: users.exam_scores_processed
    projection: "id, student_id, subject, calculate_final_score(score) as final_score"
    filter: "score >= 60"
    incremental_field: id
    incremental_order: ASC
    description: "考试成绩标准化处理"

workflow_functions:
  - name: calculate_final_score
    platform: dify
    appid: df5edd35-956d-4c50-920f-61cd1cc144d0
```

### 示例 3：多函数多转换作业

同时调用多个平台的工作流函数，配置多个转换任务：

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
  - source_table: users.scores_math
    sink_table: users.scores_math_final
    projection: "*, dpilot_add(score) as dpilot_score, n8n_normalize(score) as normalized_score"
    incremental_field: id
    description: "数学成绩处理"

  - source_table: users.scores_english
    sink_table: users.scores_english_final
    projection: "*, dify_analyze(answer) as score"
    incremental_field: id
    description: "英语主观题评分"

workflow_functions:
  - name: dpilot_add
    platform: dpilot
    appid: 12345678-1234-5678-1234-567812345678
  - name: n8n_normalize
    platform: n8n
    appid: webhook/score-normalize
  - name: dify_analyze
    platform: dify
    appid: 87654321-4321-8765-4321-876543210987
```

---

## 最佳实践

1. **增量同步优化**：对于大数据量表，始终配置 `incremental_field` 实现增量同步，避免全表扫描
2. **函数命名规范**：使用有意义的函数名，便于理解和维护
3. **测试验证**：在生产环境使用前，先在测试环境验证作业配置的正确性
4. **描述信息**：为转换任务添加清晰的描述，方便团队协作和后续维护
5. **权限控制**：确保数据库账号只授予必要的权限（源库需要读权限，目标库需要写权限）
6. **资源配置**：对于大表同步，合理配置同步并发数，避免对源库造成过大压力
7. **错误处理**：作业执行失败时，系统会自动重试，建议配置告警通知及时处理异常

---

## 常见问题

### Q: 支持哪些数据库类型？
A: 目前支持 MySQL、PostgreSQL 和 Doris 三种数据库作为源和目标端。

### Q: 一个作业可以配置多个转换任务吗？
A: 是的，transforms 是数组类型，可以配置多个源表到目标表的转换任务。

### Q: 工作流函数可以在多个转换中复用吗？
A: 是的，定义一次即可在所有 transform 的 projection 中调用。

### Q: 增量同步的原理是什么？
A: 系统会记录上次同步的最大增量字段值，下次同步时只同步大于该值的数据，实现增量更新。
