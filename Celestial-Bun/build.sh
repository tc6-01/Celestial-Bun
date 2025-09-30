#!/bin/bash

# 赛博算命系统构建脚本
# Author: Celestial-Bun Team
# Description: 用于构建和打包Celestial-Bun系统

set -e

# 版本信息
VERSION="1.0.0"
BUILD_TIME=$(date '+%Y-%m-%d %H:%M:%S')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# 构建信息
BINARY_NAME="celestial-bun"
MAIN_PACKAGE="cmd/celestial-bun"
BUILD_DIR="build"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 清理函数
clean() {
    log_info "清理构建目录..."
    rm -rf ${BUILD_DIR}
    rm -f ${BINARY_NAME}
    log_success "清理完成"
}

# 准备构建目录
prepare() {
    log_info "准备构建环境..."
    mkdir -p ${BUILD_DIR}
    log_success "构建环境准备完成"
}

# 构建二进制文件
build() {
    local os=$1
    local arch=$2
    local output_name="${BINARY_NAME}"
    
    if [[ "$os" == "windows" ]]; then
        output_name="${output_name}.exe"
    fi
    
    local output_path="${BUILD_DIR}/${os}-${arch}/${output_name}"
    
    log_info "构建 ${os}/${arch} 版本..."
    
    # 设置构建标志
    local ldflags="-X main.Version=${VERSION} -X 'main.BuildTime=${BUILD_TIME}' -X main.GitCommit=${GIT_COMMIT}"
    
    # 构建
    GOOS=$os GOARCH=$arch go build \
        -ldflags "$ldflags" \
        -o "$output_path" \
        ./${MAIN_PACKAGE}
    
    log_success "${os}/${arch} 构建完成: $output_path"
}

# 构建当前平台版本
build_current() {
    log_info "构建当前平台版本..."
    
    local ldflags="-X main.Version=${VERSION} -X 'main.BuildTime=${BUILD_TIME}' -X main.GitCommit=${GIT_COMMIT}"
    
    go build \
        -ldflags "$ldflags" \
        -o "${BINARY_NAME}" \
        ./${MAIN_PACKAGE}
    
    log_success "当前平台构建完成: ${BINARY_NAME}"
}

# 构建所有平台
build_all() {
    log_info "开始构建所有平台版本..."
    
    # Linux
    build "linux" "amd64"
    build "linux" "arm64"
    
    # macOS
    build "darwin" "amd64"
    build "darwin" "arm64"
    
    # Windows
    build "windows" "amd64"
    build "windows" "arm64"
    
    log_success "所有平台构建完成"
}

# 运行测试
test() {
    log_info "运行测试..."
    go test -v ./...
    log_success "测试通过"
}

# 显示版本信息
version() {
    echo "赛博算命系统构建脚本"
    echo "版本: ${VERSION}"
    echo "构建时间: ${BUILD_TIME}"
    echo "Git提交: ${GIT_COMMIT}"
}

# 显示帮助信息
help() {
    echo "赛博算命系统构建脚本"
    echo ""
    echo "用法:"
    echo "  $0 [命令]"
    echo ""
    echo "可用命令:"
    echo "  build         构建当前平台版本"
    echo "  build-all     构建所有平台版本"
    echo "  clean         清理构建文件"
    echo "  test          运行测试"
    echo "  version       显示版本信息"
    echo "  help          显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 build              # 构建当前平台"
    echo "  $0 build-all          # 构建所有平台"
    echo "  $0 clean              # 清理构建文件"
}

# 主函数
main() {
    case "${1:-build}" in
        "clean")
            clean
            ;;
        "build")
            prepare
            build_current
            ;;
        "build-all")
            prepare
            build_all
            ;;
        "test")
            test
            ;;
        "version")
            version
            ;;
        "help"|"-h"|"--help")
            help
            ;;
        *)
            log_error "未知命令: $1"
            echo ""
            help
            exit 1
            ;;
    esac
}

# 检查Go环境
if ! command -v go &> /dev/null; then
    log_error "Go 未安装或不在PATH中"
    exit 1
fi

# 检查是否在项目根目录
if [[ ! -f "go.mod" ]]; then
    log_error "请在项目根目录运行此脚本"
    exit 1
fi

# 执行主函数
main "$@"