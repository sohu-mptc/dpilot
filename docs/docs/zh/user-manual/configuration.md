# 配置指南

本文只回答“DPILOT 服务本身怎么配置”。

这里说的是数据库连接、服务监听、JWT、日志等运行参数；Dify、DPilot、N8N 的接入信息不属于这一层，统一放在 [平台配置](./features/platform-config.md) 中说明。

## 配置是怎么加载的

DPILOT 支持通过环境变量或 `.env` 文件加载配置。常见做法是：

- 开发或单机部署：直接使用 `.env`
- 容器或服务器环境：通过环境变量注入

如果两者同时存在，通常以环境变量为准。为了避免配置分散，建议在同一套部署环境中固定一种主方式。

## 一份最小可用配置

```env
# 数据库
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-password
DB_NAME=dpilot
DB_SSL_MODE=disable

# 服务
SERVER_PORT=10030
SERVER_HOST=0.0.0.0
GIN_MODE=release

# 认证
JWT_SECRET=change-this-in-production
JWT_EXPIRE_HOURS=24

# 日志
LOG_LEVEL=info
LOG_MAX_SIZE=64
LOG_MAX_BACKUPS=10
LOG_MAX_AGE=30
```

## 配置项说明

### 数据库配置

| 变量名 | 默认值 | 说明 |
| --- | --- | --- |
| `DB_TYPE` | `postgres` | 数据库类型，常见为 `postgres` 或 `mysql` |
| `DB_HOST` | `localhost` | 数据库主机 |
| `DB_PORT` | `5432` | 数据库端口 |
| `DB_USER` | `postgres` | 数据库用户 |
| `DB_PASSWORD` | - | 数据库密码 |
| `DB_NAME` | `dpilot` | 数据库名 |
| `DB_SSL_MODE` | `disable` | SSL 模式 |

### 服务配置

| 变量名 | 默认值 | 说明 |
| --- | --- | --- |
| `SERVER_PORT` | `10030` | 服务端口 |
| `SERVER_HOST` | `0.0.0.0` | 服务监听地址 |
| `GIN_MODE` | `debug` | 运行模式，生产环境建议使用 `release` |

### 认证配置

| 变量名 | 默认值 | 说明 |
| --- | --- | --- |
| `JWT_SECRET` | - | JWT 密钥，生产环境必须显式设置 |
| `JWT_EXPIRE_HOURS` | `24` | Token 过期时间，单位小时 |

### 日志配置

| 变量名 | 默认值 | 说明 |
| --- | --- | --- |
| `LOG_LEVEL` | `info` | 日志级别：`debug` / `info` / `warn` / `error` |
| `LOG_MAX_SIZE` | `64` | 单个日志文件最大大小，单位 MB |
| `LOG_MAX_BACKUPS` | `10` | 日志文件保留份数 |
| `LOG_MAX_AGE` | `30` | 日志保留天数 |

## 常见数据库配置示例

### PostgreSQL

```env
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-password
DB_NAME=dpilot
DB_SSL_MODE=disable
```

### MySQL

```env
DB_TYPE=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your-password
DB_NAME=dpilot
```

## 生产环境建议

- 不要继续使用默认管理员密码
- `JWT_SECRET` 必须单独设置，不要使用示例值
- `GIN_MODE` 建议设置为 `release`
- 日志保留策略需要结合磁盘容量调整
- 数据库连接信息和 JWT 密钥应通过安全方式注入，不建议硬编码到仓库中

## 这页和“平台配置”的边界

### 本页负责什么

- DPILOT 服务如何连接自身数据库
- 服务监听地址、端口、日志和认证参数
- 部署后服务本身能否正常启动

### 平台配置页负责什么

- Dify、DPilot、N8N 的连接信息
- 这些平台如何被函数和作业调用
- 平台能力是否能在控制台中测试和复用

详见 [平台配置](./features/platform-config.md)。
