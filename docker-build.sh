#!/bin/bash

# CloudClip Docker 构建和部署脚本

set -e

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}======================================${NC}"
echo -e "${GREEN}CloudClip Docker 构建脚本${NC}"
echo -e "${GREEN}======================================${NC}"

# 检查 Docker 是否安装
if ! command -v docker &> /dev/null; then
    echo -e "${RED}错误: Docker 未安装，请先安装 Docker${NC}"
    exit 1
fi

# 检查 docker-compose 是否安装
if ! command -v docker-compose &> /dev/null; then
    echo -e "${YELLOW}警告: docker-compose 未安装，将使用 docker compose 命令${NC}"
    DOCKER_COMPOSE="docker compose"
else
    DOCKER_COMPOSE="docker-compose"
fi

# 构建镜像
echo -e "\n${YELLOW}[1/3] 构建 Docker 镜像...${NC}"
docker build -t cloudclip:latest .

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ 镜像构建成功${NC}"
else
    echo -e "${RED}✗ 镜像构建失败${NC}"
    exit 1
fi

# 初始化数据目录
echo -e "\n${YELLOW}[2/3] 初始化数据目录...${NC}"
mkdir -p ./data/files
if [ -f "./data/init.sql" ] && [ ! -f "./data/cloudclip.db" ]; then
    echo -e "${GREEN}✓ 数据目录已创建，数据库将在首次运行时初始化${NC}"
else
    echo -e "${GREEN}✓ 数据目录已存在${NC}"
fi

# 启动容器
echo -e "\n${YELLOW}[3/3] 启动容器...${NC}"
$DOCKER_COMPOSE up -d

if [ $? -eq 0 ]; then
    echo -e "\n${GREEN}======================================${NC}"
    echo -e "${GREEN}✓ CloudClip 部署成功！${NC}"
    echo -e "${GREEN}======================================${NC}"
    echo -e "\n访问地址: ${YELLOW}http://localhost:8000${NC}"
    echo -e "\n使用以下命令查看日志:"
    echo -e "  ${YELLOW}$DOCKER_COMPOSE logs -f${NC}"
    echo -e "\n使用以下命令停止服务:"
    echo -e "  ${YELLOW}$DOCKER_COMPOSE down${NC}"
    echo -e "\n数据存储位置: ${YELLOW}./data/${NC}"
else
    echo -e "${RED}✗ 容器启动失败${NC}"
    exit 1
fi
