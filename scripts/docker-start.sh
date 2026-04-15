#!/bin/bash
# DPilot Docker 启动脚本

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  DPilot Docker 启动脚本${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

# 检查 Docker 是否安装
if ! command -v docker &> /dev/null; then
    echo -e "${RED}错误: Docker 未安装${NC}"
    echo "请先安装 Docker: https://docs.docker.com/get-docker/"
    exit 1
fi

if ! command -v docker compose &> /dev/null; then
    echo -e "${RED}错误: Docker Compose 未安装${NC}"
    echo "请先安装 Docker Compose: https://docs.docker.com/compose/install/"
    exit 1
fi

echo -e "${GREEN}✓ Docker 和 Docker Compose 已安装${NC}"
echo ""

# 检查 .env 文件
if [ ! -f ".env" ]; then
    echo -e "${YELLOW}⚠ .env 文件不存在，正在从 .env.example 复制...${NC}"
    if [ -f ".env.example" ]; then
        cp .env.example .env
        echo -e "${GREEN}✓ .env 文件已创建${NC}"
        echo ""
        echo -e "${YELLOW}请编辑 .env 文件修改敏感配置（密码、JWT_SECRET等）${NC}"
        read -p "按 Enter 继续，或 Ctrl+C 退出..."
    else
        echo -e "${RED}错误: .env.example 文件不存在${NC}"
        exit 1
    fi
fi

echo ""
echo -e "${GREEN}正在启动 DPilot 服务...${NC}"
echo ""

# 启动服务
docker compose -f docker/docker-compose.yaml up -d --build

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  服务启动完成！${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "访问地址："
echo -e "  前端界面: ${GREEN}http://localhost:${WEB_PORT:-3000}${NC}"
echo -e "  后端 API: ${GREEN}http://localhost:${SERVER_PORT:-10030}${NC}"
echo ""
echo "默认管理员账号："
echo -e "  用户名: ${GREEN}admin${NC}"
echo -e "  密码:   ${GREEN}admin123${NC}"
echo ""
echo -e "${YELLOW}⚠  首次登录后请立即修改管理员密码！${NC}"
echo ""
echo "常用命令："
echo "  查看日志:    docker compose -f docker/docker-compose.yaml logs -f"
echo "  停止服务:    docker compose -f docker/docker-compose.yaml stop"
echo "  重启服务:    docker compose -f docker/docker-compose.yaml restart"
echo "  删除服务:    docker compose -f docker/docker-compose.yaml down"
echo ""
echo "更多信息请查看 DOCKER.md"
echo ""
