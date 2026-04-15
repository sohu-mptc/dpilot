# 安装部署

本文只回答一个问题：如何把 DPILOT 跑起来。

环境变量、数据库参数、日志和生产环境配置，统一放到 [配置指南](./configuration.md) 中说明；这里不再重复展开。

## 先选部署方式

DPILOT 提供三种常见部署方式：

| 部署方式 | 适用场景 | 说明 |
| --- | --- | --- |
| Docker Compose | 快速体验、演示环境、中小规模部署 | 启动最直接，推荐第一次上手使用 |
| Service | 服务器常驻部署 | 适合发布包部署和传统服务器运维 |
| 源码编译运行 | 本地开发、二次开发、调试 | 适合需要改代码或调试运行机制的场景 |

如果你只是想先验证产品能力，优先使用 Docker Compose。

## 环境要求

- 操作系统：Linux / macOS
- Docker Compose：用于容器化部署
- Go 1.24+：仅源码编译需要
- Node.js 20+：仅前端开发需要
- 数据库：可使用 SQLite、PostgreSQL 或 MySQL

## 方式一：Docker Compose

这是最适合首次部署的方式。

### 步骤 1：获取代码

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
```

### 步骤 2：准备配置文件

```bash
cp .env.example .env
```

这里的 `.env` 位于仓库根目录。可以先保持默认配置直接启动。默认场景下可先使用 SQLite；如果你已经有自己的 MySQL 或 PostgreSQL，也可以在 `.env` 中替换对应连接信息。

### 步骤 3：构建镜像

先分别构建 DPILOT Server 和 DPILOT Web 本地镜像。

```bash
docker build -f docker/server/Dockerfile -t dpilot-server:latest .
docker build -f docker/web/Dockerfile -t dpilot-web:latest .
```

### 步骤 4：启动服务

```bash
docker compose -f docker/docker-compose.yaml up -d
```

### 步骤 5：检查状态

```bash
docker compose ps
```

## 方式二：Service 模式

这种方式适合在服务器上把 DPILOT 作为常驻服务部署。

### 方式 2.1：源码打包部署

#### 步骤 1：打包

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
./package.sh
```

#### 步骤 2：解压部署包

```bash
cd dist
tar -xzf dpilot_linux_*.tar.gz
cd dpilot_linux
```

#### 步骤 3：准备配置

```bash
cp .env.example .env
```

然后按你的数据库和端口环境修改 `.env`。

#### 步骤 4：启动与维护

```bash
./start.sh
./status.sh
./stop.sh
```

### 方式 2.2：Release 包部署

如果你不希望本地打包，可以直接使用发布包。

#### 步骤 1：下载发布包

从 GitHub Releases 下载最新的 `dpilot-service.tar.gz`。

#### 步骤 2：解压

```bash
tar -xzf dpilot-service.tar.gz
cd dpilot-service
```

#### 步骤 3：准备配置并启动

```bash
cp .env.example .env
./start.sh
```

## 方式三：源码编译运行

这种方式适合开发和调试。

### 步骤 1：获取代码

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
```

### 步骤 2：编译后端

```bash
cd server
make build
```

### 步骤 3：准备运行配置

在服务运行目录创建 `.env`，例如：

```env
DB_TYPE=sqlite
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-password
DB_NAME=dpilot
SERVER_PORT=10030
```

### 步骤 4：启动服务

```bash
./bin/dpilot
```

### 步骤 5：启动前端（可选）

```bash
cd web
npm install
npm run dev
```

## 安装后如何验证

服务启动成功后，通常可以通过下面两个地址验证：

- 后端 API：`http://localhost:10030`
- 前端 Web UI：`http://localhost:3000`

默认登录账号：

- 用户名：`admin`
- 密码：`admin123`

::: warning
首次登录后请立即修改默认密码。
:::

## 安装完成后下一步做什么

建议按下面顺序继续：

1. 看 [配置指南](./configuration.md)，把数据库、日志、JWT 和生产参数补齐
2. 看 [平台配置](./features/platform-config.md)，接入 Dify、DPilot 或 N8N
3. 看 [Job 配置文件](./features/job-structure.md)，开始编写第一个作业
4. 看 [作业管理](./features/job-management.md)，在控制台中创建和启动作业

## 常见判断

### 什么时候选 Docker Compose

适合先试用、做演示、验证功能链路是否可用。

### 什么时候选 Service

适合已经明确要在服务器中常驻运行，并且希望使用发布包或脚本化方式维护服务。

### 什么时候选源码编译运行

适合你需要本地调试后端、修改前端，或者直接在开发环境中观察运行行为。
