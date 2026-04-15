#!/bin/bash

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}停止 DPilot 服务${NC}"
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

# 停止 Server
echo -e "${YELLOW}停止 Server 服务...${NC}"
if [ -f ".server.pid" ]; then
    SERVER_PID=$(cat .server.pid 2>/dev/null || true)
    if [ -n "$SERVER_PID" ]; then
        stop_process $SERVER_PID "Server"
    fi
    rm -f .server.pid
fi

# 通过 ps aux 查找并停止剩余的 Server 进程
SERVER_PIDS=$(find_server_pids)
if [ -n "$SERVER_PIDS" ]; then
    for pid in $SERVER_PIDS; do
        stop_process $pid "Server"
    done
fi

# 停止 Web
echo -e "${YELLOW}停止 Web 服务...${NC}"
if [ -f ".web.pid" ]; then
    WEB_PID=$(cat .web.pid 2>/dev/null || true)
    if [ -n "$WEB_PID" ]; then
        stop_process $WEB_PID "Web"
    fi
    rm -f .web.pid
fi

# 通过 ps aux 查找并停止剩余的 Web 进程
WEB_PIDS=$(find_web_pids)
if [ -n "$WEB_PIDS" ]; then
    for pid in $WEB_PIDS; do
        stop_process $pid "Web"
    done
fi

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}所有服务已停止${NC}"
echo -e "${GREEN}========================================${NC}"
