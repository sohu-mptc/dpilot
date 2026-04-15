# DPilot 部署指南

English version: [`README_EN.md`](README_EN.md)

## 快速开始

### 1. 解压包

```bash
tar -xzf dpilot_<platform>_<version>.tar.gz
cd dpilot_<platform>
```

### 2. 配置

复制配置模板并编辑 `.env` 文件来配置所有参数：

```bash
cp .env.example .env
# 编辑 .env 文件，修改端口、数据库连接、JWT 密钥等配置
```

主要配置项包括：

```bash
# Server 端口 (默认: 10030)
SERVER_PORT=10030

# Web 端口 (默认: 3000)
WEB_PORT=3000

# 数据库连接信息
DPILOT_DB_HOST=your_db_host
DPILOT_DB_PORT=5432
DPILOT_DB_USER=postgres
DPILOT_DB_PASSWORD=your_password

# JWT 密钥 (建议修改为强密钥)
JWT_SECRET=your_strong_secret_key
JWT_EXPIRE_HOURS=168
```

### 3. 初始化数据库

首次运行前，需要初始化数据库：

```bash
# 使用 psql 连接到 PostgreSQL
psql -h your_db_host -U postgres -d dpilot < server/conf/init.postgres.sql
```

或者根据实际数据库类型，导入 `server/conf/` 下对应的初始化脚本。

### 4. 启动服务

```bash
./start.sh
```

启动脚本会：
- 启动 Server (监听 http://0.0.0.0:10030)
- 启动 Web (监听 http://0.0.0.0:3000)
- 将 Web 下的 `/v1/api/*` 同源请求反向代理到本机 Server
- 创建日志文件在 `server/log/` 目录

### 5. 访问应用

打开浏览器访问：
- Web 界面: http://localhost:3000
- Server API: http://localhost:10030

### 6. 停止服务

```bash
./stop.sh
```

## 目录结构

```
dpilot_<platform>/
├── README.md              # 本文件
├── README_EN.md           # 英文部署指南
├── .env.example           # 配置文件模板
├── .env                   # 实际配置文件 (需要从 .env.example 复制)
├── start.sh               # 启动脚本
├── stop.sh                # 停止脚本
├── server/                # Server 后台服务
│   ├── dpilot             # Server 可执行文件 (Linux/Mac)
│   ├── conf/
│   │   ├── init.postgres.sql  # PostgreSQL 数据库初始化脚本
│   │   ├── init.mysql.sql     # MySQL 数据库初始化脚本
│   │   ├── init.sqlite.sql    # SQLite 数据库初始化脚本
│   │   └── log_conf.json      # 日志配置
│   └── log/               # 日志目录
└── web/                   # Web 前端应用
    ├── dist/              # 编译后的前端文件
    └── ...
```

## 配置说明

所有配置都在 `.env` 文件中：

### 修改端口

```bash
# 修改 Server 端口
SERVER_PORT=8080

# 修改 Web 端口
WEB_PORT=8000
```

然后重新启动服务：

```bash
./stop.sh
./start.sh
```

### 修改数据库连接

```bash
DPILOT_DB_HOST=your_database_host
DPILOT_DB_PORT=5432
DPILOT_DB_USER=your_username
DPILOT_DB_PASSWORD=your_password
```

### 修改 JWT 密钥

```bash
JWT_SECRET=your_very_strong_secret_key_here
JWT_EXPIRE_HOURS=168
```

## 日志查看

服务日志保存在 `server/log/` 目录：

```bash
# 查看 Server 日志
tail -f server/log/server.log

# 查看 Web 日志
tail -f server/log/web.log
```

## 故障排查

### 端口被占用

如果启动时提示端口被占用，可以：

1. 修改 `.env` 中的端口号
2. 或者停止占用该端口的其他服务

### 数据库连接失败

检查：
1. 数据库服务是否运行
2. `.env` 中的数据库配置是否正确
3. 数据库用户是否有权限
4. 防火墙是否允许连接

### Web 无法连接到 Server

检查：
1. Server 是否正常运行 (查看 `server/log/server.log`)
2. Server 端口是否正确
3. 防火墙是否允许连接

## 系统要求

- **Linux**: glibc 2.17+
- **macOS**: 10.12+
- **数据库**: PostgreSQL 9.6+
- **浏览器**: Chrome, Firefox, Safari, Edge (最新版本)

## 支持的平台

- Linux (x86_64)
- macOS (Intel x86_64)
- macOS (Apple Silicon arm64)

## 更新日志

查看项目 CHANGELOG.md 了解版本更新信息。

## 许可证

MIT License

## 技术支持

如有问题，请查看项目文档或提交 Issue。
