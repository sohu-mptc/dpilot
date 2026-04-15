#!/bin/bash
# DPilot Docker 停止脚本

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

# 颜色输出
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}========================================${NC}"
echo -e "${YELLOW}  DPilot Docker 停止脚本${NC}"
echo -e "${YELLOW}========================================${NC}"
echo ""

read -p "确定要停止 DPilot 服务吗？(y/N): " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "已取消"
    exit 0
fi

echo ""
echo "正在停止服务..."
docker compose stop

echo ""
echo -e "${GREEN}✓ 服务已停止${NC}"
echo ""
echo "提示："
echo "  如需删除容器和网络：docker compose down"
echo "  如需删除所有数据：  docker compose down -v"
echo ""
