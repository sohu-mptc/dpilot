#!/bin/bash

set -e

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 配置
PROJECT_NAME="dpilot"
VERSION=$(git describe --tags --always 2>/dev/null || echo "dev")
DIST_DIR="./dist"
BUILD_DIR="./build"
PLATFORMS=("linux/amd64" "darwin/amd64" "darwin/arm64")
PLATFORM_NAMES=("linux" "mac_x86" "mac_arm64")

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}DPilot 打包脚本${NC}"
echo -e "${GREEN}版本: $VERSION${NC}"
echo -e "${GREEN}========================================${NC}"

# 清理旧的构建目录
echo -e "${YELLOW}[1/5] 清理旧的构建文件...${NC}"
rm -rf "$BUILD_DIR" "$DIST_DIR"
mkdir -p "$BUILD_DIR" "$DIST_DIR"

# 构建 Web
echo -e "${YELLOW}[2/5] 构建 Web 应用...${NC}"
cd web
npm install --legacy-peer-deps > /dev/null 2>&1 || npm install > /dev/null 2>&1
npm run build > /dev/null 2>&1
cd ..

# 编译 Server（多平台）
echo -e "${YELLOW}[3/5] 编译 Server（多平台）...${NC}"
cd server

for i in "${!PLATFORMS[@]}"; do
    platform="${PLATFORMS[$i]}"
    platform_name="${PLATFORM_NAMES[$i]}"

    IFS='/' read -r os arch <<< "$platform"

    echo -e "${YELLOW}  编译 $platform_name ($os/$arch)...${NC}"

    GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -o ../build/bin/dpilot_$platform_name cmd/dpilot/dpilot.go
done

cd ..

# 打包每个平台
echo -e "${YELLOW}[4/5] 打包各平台版本...${NC}"

for i in "${!PLATFORM_NAMES[@]}"; do
    platform_name="${PLATFORM_NAMES[$i]}"

    echo -e "${YELLOW}  打包 $platform_name...${NC}"

    # 创建临时打包目录
    package_dir="$BUILD_DIR/${PROJECT_NAME}_${platform_name}"
    rm -rf "$package_dir"
    mkdir -p "$package_dir"

    # 复制 server 相关文件
    mkdir -p "$package_dir/server"
    cp "build/bin/dpilot_$platform_name" "$package_dir/server/dpilot"

    # 复制 server 配置文件
    mkdir -p "$package_dir/server/conf"
    cp server/conf/init.postgres.sql "$package_dir/server/conf/"
    cp server/conf/init.mysql.sql "$package_dir/server/conf/"
    cp server/conf/init.sqlite.sql "$package_dir/server/conf/"
    cp server/conf/log_conf.json "$package_dir/server/conf/log_conf.json"
    mkdir -p "$package_dir/server/log"

    # 复制 web 文件
    mkdir -p "$package_dir/web"
    cp -r web/dist "$package_dir/web/"

    # 复制启动脚本
    cp scripts/start.sh "$package_dir/"
    cp scripts/stop.sh "$package_dir/"
    cp scripts/status.sh "$package_dir/"
    cp scripts/serve-web.py "$package_dir/"

    # 复制 README
    cp scripts/README.md "$package_dir/"
    cp scripts/README_EN.md "$package_dir/"

    # 复制配置文件模板（合并后的单一配置文件）
    cp scripts/.env.example "$package_dir/.env.example"

    # 设置脚本权限
    chmod +x "$package_dir/start.sh"
    chmod +x "$package_dir/stop.sh"
    chmod +x "$package_dir/status.sh"

    # 打包成 tar.gz
    cd "$BUILD_DIR"
    # macOS: COPYFILE_DISABLE=1 避免打包 ._* 文件和扩展属性
    # 根据操作系统选择合适的 tar 选项
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS (BSD tar)
        COPYFILE_DISABLE=1 tar --no-xattrs --no-mac-metadata -czf "../$DIST_DIR/${PROJECT_NAME}_${platform_name}_${VERSION}.tar.gz" "${PROJECT_NAME}_${platform_name}"
    else
        # Linux (GNU tar)
        tar -czf "../$DIST_DIR/${PROJECT_NAME}_${platform_name}_${VERSION}.tar.gz" "${PROJECT_NAME}_${platform_name}"
    fi
    cd ..

    echo -e "${GREEN}  ✓ $platform_name 打包完成${NC}"
done

# 生成校验和
echo -e "${YELLOW}[5/5] 生成校验和...${NC}"
cd "$DIST_DIR"
sha256sum *.tar.gz > SHA256SUMS
cd ..

# 输出总结
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}打包完成！${NC}"
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}输出文件位置: $DIST_DIR/${NC}"
echo ""
ls -lh "$DIST_DIR"/*.tar.gz
echo ""
echo -e "${GREEN}校验和:${NC}"
cat "$DIST_DIR/SHA256SUMS"
echo ""
echo -e "${YELLOW}使用方法:${NC}"
echo "1. 解压: tar -xzf dpilot_<platform>_${VERSION}.tar.gz"
echo "2. 进入目录: cd dpilot_<platform>"
echo "3. 配置: cp .env.example .env 并编辑 .env 文件"
echo "4. 启动: ./start.sh"
echo "5. 状态: ./status.sh"
echo "6. 停止: ./stop.sh"
echo ""
