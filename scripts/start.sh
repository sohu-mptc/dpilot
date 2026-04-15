#!/bin/bash

set -e

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# 加载配置
if [ -f ".env" ]; then
    source .env
else
    echo -e "${RED}错误: 找不到 .env 文件${NC}"
    echo -e "${YELLOW}请先执行: cp .env.example .env 并编辑配置${NC}"
    exit 1
fi

# 默认值
SERVER_PORT=${SERVER_PORT:-10030}
WEB_PORT=${WEB_PORT:-3000}
SERVER_HOST=${SERVER_HOST:-0.0.0.0}
WEB_HOST=${WEB_HOST:-0.0.0.0}

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}启动 DPilot 服务${NC}"
echo -e "${GREEN}========================================${NC}"

# 通过 ps aux 查找 Server 进程 (匹配 ./dpilot 或 server/dpilot 或 dpilot)
find_server_pids() {
    ps aux | grep -E "[/]dpilot |[d]pilot$" | awk '{print $2}' || true
}

# 通过 ps aux 查找 Web 进程 (匹配 serve-web.py)
find_web_pids() {
    ps aux | grep "[s]erve-web.py" | awk '{print $2}' || true
}

# 停止进程的函数
stop_process() {
    local pid=$1
    local name=$2
    if kill -0 $pid 2>/dev/null; then
        echo -e "${YELLOW}停止 $name (PID: $pid)...${NC}"
        kill $pid 2>/dev/null || true
        sleep 1
        if kill -0 $pid 2>/dev/null; then
            echo -e "${YELLOW}强制停止 $name...${NC}"
            kill -9 $pid 2>/dev/null || true
            sleep 1
        fi
        if ! kill -0 $pid 2>/dev/null; then
            echo -e "${GREEN}✓ $name 已停止${NC}"
        fi
    fi
}

# 清理已存在的进程
echo -e "${YELLOW}清理已存在的进程...${NC}"

# 1. 通过 PID 文件停止
if [ -f ".server.pid" ]; then
    SERVER_PID=$(cat .server.pid 2>/dev/null || true)
    if [ -n "$SERVER_PID" ]; then
        stop_process $SERVER_PID "Server"
    fi
    rm -f .server.pid
fi

if [ -f ".web.pid" ]; then
    WEB_PID=$(cat .web.pid 2>/dev/null || true)
    if [ -n "$WEB_PID" ]; then
        stop_process $WEB_PID "Web"
    fi
    rm -f .web.pid
fi

# 2. 通过 ps aux 查找并停止剩余的 Server 进程
SERVER_PIDS=$(find_server_pids)
if [ -n "$SERVER_PIDS" ]; then
    for pid in $SERVER_PIDS; do
        stop_process $pid "Server"
    done
fi

# 3. 通过 ps aux 查找并停止剩余的 Web 进程
WEB_PIDS=$(find_web_pids)
if [ -n "$WEB_PIDS" ]; then
    for pid in $WEB_PIDS; do
        stop_process $pid "Web"
    done
fi

# 等待进程完全停止
sleep 2

# 检查端口是否被占用
check_port() {
    local port=$1
    local name=$2

    if command -v lsof &> /dev/null; then
        if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1; then
            echo -e "${RED}错误: 端口 $port 已被占用 ($name)${NC}"
            return 1
        fi
    elif command -v netstat &> /dev/null; then
        if netstat -tuln 2>/dev/null | grep -q ":$port "; then
            echo -e "${RED}错误: 端口 $port 已被占用 ($name)${NC}"
            return 1
        fi
    fi
    return 0
}

# 检查端口
check_port $SERVER_PORT "Server" || exit 1
check_port $WEB_PORT "Web" || exit 1

# 创建日志目录
mkdir -p server/log

# 启动 Server
echo -e "${YELLOW}启动 Server (端口: $SERVER_PORT)...${NC}"

# 设置环境变量
export DPILOT_HTTP_PORT=$SERVER_PORT
export DPILOT_HTTP_HOST=$SERVER_HOST

# Linux/Mac
cd server
./dpilot > log/server.log 2>&1 &
SERVER_PID=$!
cd ..

echo -e "${GREEN}✓ Server 已启动 (PID: $SERVER_PID)${NC}"

# 启动 Web
echo -e "${YELLOW}启动 Web (端口: $WEB_PORT)...${NC}"

cd web

# 检查 dist 目录是否存在
if [ ! -d "dist" ]; then
    echo -e "${RED}错误: 找不到 dist 目录${NC}"
    exit 1
fi

# 返回到项目根目录
cd ..

export API_PROXY_TARGET="http://127.0.0.1:${SERVER_PORT}"

# 使用独立的 Python SPA 服务器 - 不需要 npm 依赖
echo -e "${YELLOW}启动 Web 服务（端口: $WEB_PORT）...${NC}"
echo -e "${YELLOW}使用 Python SPA 服务器（支持 React Router 刷新）...${NC}"

# 检查是否有 serve-web.py 在 scripts 目录或当前目录 (使用绝对路径)
if [ -f "$SCRIPT_DIR/scripts/serve-web.py" ]; then
    python3 "$SCRIPT_DIR/scripts/serve-web.py" $WEB_PORT > "$SCRIPT_DIR/server/log/web.log" 2>&1 &
elif [ -f "$SCRIPT_DIR/serve-web.py" ]; then
    python3 "$SCRIPT_DIR/serve-web.py" $WEB_PORT > "$SCRIPT_DIR/server/log/web.log" 2>&1 &
else
    echo -e "${RED}错误: 找不到 serve-web.py (在 $SCRIPT_DIR 或 $SCRIPT_DIR/scripts/ 中)${NC}"
    exit 1
fi
WEB_PID=$!

echo -e "${GREEN}✓ Web 已启动 (PID: $WEB_PID)${NC}"

# 保存 PID 到文件
echo $SERVER_PID > .server.pid
echo $WEB_PID > .web.pid

# 验证服务是否启动成功
wait_for_service() {
    local port=$1
    local name=$2
    local max_attempts=30
    local attempt=1

    echo -e "${YELLOW}等待 $name 启动...${NC}"

    while [ $attempt -le $max_attempts ]; do
        if command -v lsof &> /dev/null; then
            if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1; then
                echo -e "${GREEN}✓ $name 启动成功${NC}"
                return 0
            fi
        elif command -v netstat &> /dev/null; then
            if netstat -tuln 2>/dev/null | grep -q ":$port "; then
                echo -e "${GREEN}✓ $name 启动成功${NC}"
                return 0
            fi
        else
            # 如果没有 lsof 或 netstat，简单检查进程是否存在
            if [ "$name" = "Server" ] && kill -0 $SERVER_PID 2>/dev/null; then
                echo -e "${GREEN}✓ $name 启动成功${NC}"
                return 0
            fi
            if [ "$name" = "Web" ] && kill -0 $WEB_PID 2>/dev/null; then
                echo -e "${GREEN}✓ $name 启动成功${NC}"
                return 0
            fi
        fi

        sleep 1
        attempt=$((attempt + 1))
    done

    echo -e "${RED}错误: $name 启动超时${NC}"
    return 1
}

# 验证 Server
wait_for_service $SERVER_PORT "Server" || {
    echo -e "${RED}Server 启动失败，请查看日志: server/log/server.log${NC}"
    # 清理已启动的进程
    if kill -0 $SERVER_PID 2>/dev/null; then
        kill $SERVER_PID 2>/dev/null
    fi
    if kill -0 $WEB_PID 2>/dev/null; then
        kill $WEB_PID 2>/dev/null
    fi
    rm -f .server.pid .web.pid
    exit 1
}

# 验证 Web
wait_for_service $WEB_PORT "Web" || {
    echo -e "${RED}Web 启动失败，请查看日志: server/log/web.log${NC}"
    # 清理已启动的进程
    if kill -0 $SERVER_PID 2>/dev/null; then
        kill $SERVER_PID 2>/dev/null
    fi
    if kill -0 $WEB_PID 2>/dev/null; then
        kill $WEB_PID 2>/dev/null
    fi
    rm -f .server.pid .web.pid
    exit 1
}

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}所有服务已启动${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${GREEN}Server:${NC}"
echo "  PID: $SERVER_PID"
echo "  地址: http://$SERVER_HOST:$SERVER_PORT"
echo "  日志: server/log/server.log"
echo ""
echo -e "${GREEN}Web:${NC}"
echo "  PID: $WEB_PID"
echo "  地址: http://$WEB_HOST:$WEB_PORT"
echo "  日志: server/log/web.log"
echo ""
echo -e "${YELLOW}停止服务: ./stop.sh${NC}"
echo ""
