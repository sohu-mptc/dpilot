# Server

`server/` 是 DPILOT 的 Go 后端服务，负责认证、平台配置管理、作业执行、进度跟踪以及对 Web Portal 提供 API。

English version: [`README_EN.md`](README_EN.md)

项目级介绍、部署方式和用户手册请看上级目录 [`../README.md`](../README.md) 与 [`../docs/docs/`](../docs/docs/)。

## 环境要求

- Go 1.24+
- PostgreSQL、MySQL、SQLite 中的一种可用数据库

## 常用命令

```bash
cd server
make mod-download
make fmt
make vet
make test
make build
```

构建完成后可执行：

```bash
./bin/dpilot
```

## Makefile 目标

- `make build`：构建主服务二进制
- `make test`：运行测试
- `make coverage`：生成覆盖率报告
- `make fmt`：运行 `gofmt`
- `make vet`：运行 `go vet`
- `make release`：生成多平台发布二进制

## 目录结构

```text
server/
├── cmd/dpilot/        # 服务入口
├── conf/              # 初始化 SQL 与日志配置
├── pkg/               # 核心业务逻辑与平台集成
├── Makefile
├── go.mod
└── go.sum
```

## 配置与初始化

- 数据库初始化脚本位于 `server/conf/`
- Docker Compose 默认会加载 `server/conf/init.postgres.sql`
- 日志配置文件位于 `server/conf/log_conf.json`

## 开发关注点

- HTTP 入口从 `cmd/dpilot/` 启动
- 核心业务与平台集成代码集中在 `pkg/`
- 若调整数据库初始化逻辑，需要同步检查 `server/conf/` 下的 SQL 脚本
- 根目录 [`../package.sh`](../package.sh) 会打包服务二进制和 `server/conf/` 下的初始化文件
