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
echo -e "${GREEN}DPilot 服务状态${NC}"
echo -e "${GREEN}========================================${NC}"

SERVER_RUNNING=false
WEB_RUNNING=false
SERVER_PID=""
WEB_PID=""

# 检查 Server
if [ -f ".server.pid" ]; then
    SERVER_PID=$(cat .server.pid)
    if kill -0 $SERVER_PID 2>/dev/null; then
        SERVER_RUNNING=true
        echo -e "${GREEN}✓ Server 正在运行 (PID: $SERVER_PID)${NC}"
    else
        echo -e "${RED}✗ Server 未运行 (PID 文件存在但进程不存在)${NC}"
        rm -f .server.pid
    fi
else
    echo -e "${RED}✗ Server 未运行${NC}"
fi

# 检查 Web
if [ -f ".web.pid" ]; then
    WEB_PID=$(cat .web.pid)
    if kill -0 $WEB_PID 2>/dev/null; then
        WEB_RUNNING=true
        echo -e "${GREEN}✓ Web 正在运行 (PID: $WEB_PID)${NC}"
    else
        echo -e "${RED}✗ Web 未运行 (PID 文件存在但进程不存在)${NC}"
        rm -f .web.pid
    fi
else
    echo -e "${RED}✗ Web 未运行${NC}"
fi

echo -e "${GREEN}========================================${NC}"

if [ "$SERVER_RUNNING" = true ] && [ "$WEB_RUNNING" = true ]; then
    echo -e "${GREEN}所有服务正常运行${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo -e "${GREEN}Server:${NC}"
    echo "  PID: $SERVER_PID"
    echo ""
    echo -e "${GREEN}Web:${NC}"
    echo "  PID: $WEB_PID"
    echo ""
    exit 0
else
    echo -e "${YELLOW}部分或全部服务未运行${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo -e "${YELLOW}启动服务: ./start.sh${NC}"
    echo -e "${YELLOW}停止服务: ./stop.sh${NC}"
    echo ""
    exit 1
fi
