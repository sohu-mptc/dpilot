# 部署安装

这一页只做一件事：用最短路径把 DPILOT 跑起来。

如果你是第一次接触 DPILOT，建议先用 Docker Compose 启动一套可访问的环境，确认 Web Portal 和 API 都能正常工作，再继续看后面的示例和核心概念。

## 环境要求

- **操作系统**：Linux / macOS
- **Docker / Docker Compose**：推荐首次体验使用
- **Go**：1.24+，仅源码编译时需要
- **Node.js**：18+，仅前端本地开发时需要
- **数据库**：默认可直接使用 SQLite；生产环境建议使用 PostgreSQL 或 MySQL

## 推荐路径

如果你只是想先跑起来，请直接使用下面的 Docker Compose 方式。

Service 模式和源码运行更适合下面两类情况：

- 你准备把服务部署到固定服务器
- 你需要本地编译、调试或做二次开发

## 方式一：Docker Compose

这是最适合首次体验的方式。

### 步骤 1：获取代码

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
```

### 步骤 2：准备环境变量

```bash
cp .env.example .env
```

这里的 `.env` 位于仓库根目录。默认情况下可以直接启动，你也可以按需要修改 `.env` 中的端口、密码和数据库连接配置。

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

### 步骤 5：确认容器状态

```bash
docker compose ps
```

## 启动后如何验证

服务启动成功后，可以访问：

- **Web Portal**：`http://localhost:3000`
- **API**：`http://localhost:10030`

默认账号：

- 用户名：`admin`
- 密码：`admin123`

::: warning
首次登录后请立即修改默认密码！
:::

如果你能正常登录，说明这一步已经完成。下一步建议直接去跑第一个作业示例。

## 其他部署方式

### Service 模式

适合部署到传统服务器环境。

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot
./package.sh
cd dist
tar -xzf dpilot_linux_*.tar.gz
cd dpilot_linux
cp .env.example .env
./start.sh
```

常用命令：

```bash
./status.sh
./stop.sh
```

### 源码运行

适合本地开发和二次开发。

```bash
git clone https://github.com/sohu-mptc/dpilot.git
cd dpilot/server
make build
./bin/dpilot
```

如果需要本地启动前端：

```bash
cd ../web
npm install
npm run dev
```

## 更完整的安装与配置

如果你需要更详细的部署说明、环境变量和数据库配置，请继续看：

- [用户手册 / 安装部署](../user-manual/installation.md)
- [用户手册 / 配置指南](../user-manual/configuration.md)

## 下一步

- 已经把系统跑起来：继续看 [快速实战示例](./quick-example.md)
- 想先理解产品模型：看 [什么是 DPILOT](./what-is-dpilot.md)
- 想理解运行机制：看 [核心概念](./core-concepts.md)
