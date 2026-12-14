#!/bin/bash

# 企业站点导航系统 - Docker 快速启动脚本
# 用途: 快速启动 Docker 容器

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查 Docker 是否安装
check_docker() {
    if ! command -v docker &> /dev/null; then
        print_error "Docker 未安装，请先安装 Docker"
        exit 1
    fi
    print_success "Docker 已安装"
}

# 检查 Docker Compose 是否安装
check_docker_compose() {
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose 未安装，请先安装 Docker Compose"
        exit 1
    fi
    print_success "Docker Compose 已安装"
}

# 创建必要的目录
create_directories() {
    print_info "创建必要的目录..."
    mkdir -p data logs backups
    print_success "目录创建完成"
}

# 检查端口是否被占用
check_port() {
    local port=9898
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1; then
        print_warning "端口 $port 已被占用"
        print_info "正在查找占用进程..."
        lsof -i :$port
        read -p "是否要停止占用端口的进程? (y/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            print_info "停止占用端口的进程..."
            lsof -ti:$port | xargs kill -9 2>/dev/null || true
            print_success "进程已停止"
        else
            print_error "请手动停止占用端口的进程后再试"
            exit 1
        fi
    fi
}

# 停止现有容器
stop_existing() {
    print_info "检查现有容器..."
    if docker-compose ps | grep -q "Up"; then
        print_warning "发现运行中的容器，正在停止..."
        docker-compose down
        print_success "容器已停止"
    fi
}

# 构建并启动容器
start_containers() {
    print_info "构建并启动容器..."
    docker-compose up -d --build
    print_success "容器启动成功"
}

# 等待服务就绪
wait_for_service() {
    print_info "等待服务启动..."
    local max_attempts=30
    local attempt=0
    
    while [ $attempt -lt $max_attempts ]; do
        if curl -s http://localhost:9898/health > /dev/null 2>&1; then
            print_success "服务已就绪"
            return 0
        fi
        attempt=$((attempt + 1))
        echo -n "."
        sleep 1
    done
    
    echo
    print_error "服务启动超时"
    print_info "查看日志: docker-compose logs -f"
    return 1
}

# 显示访问信息
show_info() {
    echo
    echo "=========================================="
    echo "  企业站点导航系统已成功启动！"
    echo "=========================================="
    echo
    echo "📱 访问地址:"
    echo "  前台页面: http://localhost:9898"
    echo "  后台管理: http://localhost:9898/admin.html"
    echo "  登录页面: http://localhost:9898/login.html"
    echo
    echo "🔐 默认密码: Admin@2026!"
    echo
    echo "📝 常用命令:"
    echo "  查看日志: docker-compose logs -f"
    echo "  停止服务: docker-compose down"
    echo "  重启服务: docker-compose restart"
    echo "  查看状态: docker-compose ps"
    echo
    echo "=========================================="
}

# 主函数
main() {
    echo
    echo "=========================================="
    echo "  企业站点导航系统 - Docker 启动脚本"
    echo "=========================================="
    echo
    
    # 检查依赖
    check_docker
    check_docker_compose
    
    # 创建目录
    create_directories
    
    # 检查端口
    check_port
    
    # 停止现有容器
    stop_existing
    
    # 启动容器
    start_containers
    
    # 等待服务就绪
    if wait_for_service; then
        show_info
    else
        print_error "启动失败，请检查日志"
        docker-compose logs --tail=50
        exit 1
    fi
}

# 执行主函数
main
