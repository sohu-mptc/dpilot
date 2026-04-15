# 快速实战示例

这一页的目标很明确：跑通你的第一个 DPILOT 作业。

我们会完成一条最小链路：

- 从 MySQL 读取成绩数据
- 通过 Dify 工作流把 `score` 做 `+1` 处理
- 将结果写入 PostgreSQL

## 前置准备

- 你已经按 [部署安装](./getting-started.md) 启动了 DPILOT
- 你有一个可用的 Dify 平台
- 你已经在 Dify 中创建并发布了一个简单工作流

这个工作流需要满足：

- 输入参数为 `score`
- 输出字段也为 `score`
- 返回值等于输入值 `+1`

## 步骤 1：配置 Dify 平台连接

打开 `http://localhost:3000/configs`，在 “Dify & DPilot 配置” 中填写：

- Dify 平台地址
- 如果你准备使用 DPILOT 内置引擎执行 Dify 工作流，再额外填写 Dify 数据库信息

![img.png](img.png)

如果你这次示例只使用 `platform: dify`，只配置 Dify 平台地址即可。

## 步骤 2：准备 source 和 sink

下面准备两张表：

- MySQL 中的源表 `users.scores`
- PostgreSQL 中的目标表 `users.scores`

### MySQL 源表

```sql
CREATE DATABASE IF NOT EXISTS users;

CREATE TABLE users.scores (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    score INT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO users.scores (name, score) VALUES
('张三', 85),
('李四', 90),
('王五', 78);
```

### PostgreSQL 目标表

```sql
CREATE TABLE users.scores (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    score INT NOT NULL
);
```

## 步骤 3：编写最小作业配置

创建一个 `job.yaml`：

```yaml
source:
  type: mysql
  ip: 你的MySQL地址
  port: 3306
  username: dpilot
  password: dpilot123

sink:
  type: postgres
  ip: 你的PostgreSQL地址
  port: 5432
  username: dpilot
  password: dpilot123

transforms:
  - source_table: users.scores
    sink_table: users.scores
    projection: "*, math_add_simple(score) as score"
    incremental_field: id
    incremental_order: ASC
    description: quick_start_demo

workflow_functions:
  - name: math_add_simple
    platform: dify
    appid: 你的Dify工作流AppID
```

这份配置表达的是：

- 从 MySQL 读取 `users.scores`
- 在同步过程中调用 `math_add_simple(score)`
- 将处理后的结果写入 PostgreSQL

## 步骤 4：提交并启动作业

1. 打开 `http://localhost:3000/`
2. 登录系统
3. 进入“作业管理”
4. 点击“新建作业”
5. 粘贴或上传 `job.yaml`
6. 保存作业
7. 手动启动该作业

这里要注意：作业创建后不会自动执行，必须显式启动。

## 步骤 5：查看执行状态

你可以通过两个页面观察执行情况：

- “作业管理”：查看作业是否已启动、是否仍在运行
- “作业跟踪”：查看总进度、成功数、失败数和分区进度

如果执行失败，优先检查：

- Dify 平台地址是否配置正确
- Dify 工作流是否已发布
- `appid` 是否填写正确
- 源库和目标库连接信息是否可达

## 步骤 6：验证结果

在 PostgreSQL 中查询结果：

```sql
SELECT * FROM users.scores;
```

如果一切正常，你应该看到：

- 数据已经从 MySQL 同步到 PostgreSQL
- `score` 字段经过 `math_add_simple` 处理后，每条记录都比原值大 `1`

## 下一步

- 想理解作业结构：看 [Job 配置文件参考](../user-manual/features/job-structure.md)
- 想理解运行机制：看 [作业运行原理](../user-manual/features/job-running-principles.md)
- 想继续补概念：看 [核心概念](./core-concepts.md)
