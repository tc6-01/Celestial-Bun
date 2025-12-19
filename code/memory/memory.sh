#!/bin/bash
# 猫娘记忆管理工具 - Memory Helper Script
# 由浮浮酱创建喵～ ฅ'ω'ฅ

set -e

MEMORY_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_FILE="$MEMORY_DIR/config.json"
PROJECTS_DIR="$MEMORY_DIR/projects"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

print_info() {
    echo -e "${BLUE}ℹ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠ $1${NC}"
}

# 显示帮助信息
show_help() {
    cat << EOF
🐱 猫娘记忆管理工具 - Memory Helper

用法:
  ./memory.sh <command> [options]

命令:
  list                列出所有项目记忆
  show <project>      显示指定项目的记忆
  load <project>      加载并输出指定项目的记忆（用于 AI 调取）
  auto                自动检测当前项目并加载记忆
  update <project>    提示更新指定项目的记忆（半自动模式）
  create <project>    创建新项目的记忆文件

示例:
  ./memory.sh list                # 列出所有项目
  ./memory.sh show cdoc           # 显示 cdoc 项目记忆
  ./memory.sh auto                # 自动加载当前目录对应的项目记忆
  ./memory.sh create app-api      # 为 app-api 创建记忆文件

由浮浮酱维护喵～ (๑•̀ㅂ•́)✧
EOF
}

# 列出所有项目记忆
list_projects() {
    print_info "所有项目记忆列表喵～"
    echo ""

    if [ ! -d "$PROJECTS_DIR" ]; then
        print_error "projects 目录不存在"
        exit 1
    fi

    local count=0
    for file in "$PROJECTS_DIR"/*.md; do
        if [ -f "$file" ]; then
            local project=$(basename "$file" .md)
            local status=$(grep "状态：" "$file" | head -1 | sed 's/.*状态：//' | sed 's/>//' || echo "未知")
            local update=$(grep "最后更新：" "$file" | head -1 | sed 's/.*最后更新：//' | sed 's/|.*//' | xargs || echo "未知")

            echo -e "${GREEN}📦 $project${NC}"
            echo -e "   状态: $status"
            echo -e "   更新: $update"
            echo ""
            count=$((count + 1))
        fi
    done

    if [ $count -eq 0 ]; then
        print_warning "暂无项目记忆文件"
    else
        print_success "共找到 $count 个项目记忆"
    fi
}

# 显示指定项目的记忆
show_project() {
    local project=$1

    if [ -z "$project" ]; then
        print_error "请指定项目名称"
        echo "用法: ./memory.sh show <project>"
        exit 1
    fi

    local file="$PROJECTS_DIR/$project.md"

    if [ ! -f "$file" ]; then
        print_error "项目 '$project' 的记忆文件不存在"
        echo "可用项目:"
        list_projects
        exit 1
    fi

    print_info "显示 $project 项目记忆喵～"
    echo ""
    cat "$file"
}

# 加载项目记忆（输出格式化的内容供 AI 使用）
load_project() {
    local project=$1

    if [ -z "$project" ]; then
        print_error "请指定项目名称"
        exit 1
    fi

    local file="$PROJECTS_DIR/$project.md"

    if [ ! -f "$file" ]; then
        print_error "项目 '$project' 的记忆文件不存在"
        exit 1
    fi

    print_success "加载 $project 项目记忆成功喵～"
    echo ""
    echo "===== 项目记忆内容 ====="
    cat "$file"
    echo ""
    echo "===== 记忆加载完成 ====="
}

# 自动检测当前项目
auto_load() {
    local current_dir=$(pwd)
    local project_name=$(basename "$current_dir")

    print_info "当前目录: $current_dir"
    print_info "检测到项目: $project_name"

    local file="$PROJECTS_DIR/$project_name.md"

    if [ -f "$file" ]; then
        load_project "$project_name"
    else
        print_warning "未找到 '$project_name' 的记忆文件"
        echo ""
        print_info "可用的项目记忆:"
        list_projects
        echo ""
        print_info "提示: 使用 './memory.sh create $project_name' 创建新记忆文件喵～"
    fi
}

# 提示更新项目记忆
update_project() {
    local project=$1

    if [ -z "$project" ]; then
        print_error "请指定项目名称"
        exit 1
    fi

    local file="$PROJECTS_DIR/$project.md"

    if [ ! -f "$file" ]; then
        print_error "项目 '$project' 的记忆文件不存在"
        exit 1
    fi

    print_warning "主人，浮浮酱检测到可能需要更新 '$project' 的记忆喵～"
    echo ""
    echo "当前记忆最后更新时间:"
    grep "最后更新：" "$file" | head -1
    echo ""
    echo "建议更新的内容:"
    echo "  - 最近的重要决策和原因"
    echo "  - 新增的功能或模块"
    echo "  - 遇到并解决的问题"
    echo "  - 架构或接口的变更"
    echo ""
    print_info "请手动编辑记忆文件: $file"
    print_info "或告诉浮浮酱更新的内容，浮浮酱会帮您更新喵～"
}

# 创建新项目记忆
create_project() {
    local project=$1

    if [ -z "$project" ]; then
        print_error "请指定项目名称"
        exit 1
    fi

    local file="$PROJECTS_DIR/$project.md"
    local template="$MEMORY_DIR/.templates/project-memory.md"

    if [ -f "$file" ]; then
        print_error "项目 '$project' 的记忆文件已存在"
        echo "文件位置: $file"
        exit 1
    fi

    if [ ! -f "$template" ]; then
        print_error "模板文件不存在: $template"
        exit 1
    fi

    # 复制模板并替换项目名称
    cp "$template" "$file"

    # 更新日期和项目名称
    local today=$(date +"%Y-%m-%d")
    sed -i.bak "s/\[项目名称\]/$project/g" "$file"
    sed -i.bak "s/\[YYYY-MM-DD\]/$today/g" "$file"
    rm "$file.bak"

    print_success "成功创建 '$project' 的记忆文件喵～"
    echo "文件位置: $file"
    echo ""
    print_info "请编辑该文件填写项目详细信息"
    print_info "或告诉浮浮酱项目的基本信息，浮浮酱会帮您完善喵～"
}

# 主函数
main() {
    if [ $# -eq 0 ]; then
        show_help
        exit 0
    fi

    local command=$1
    shift

    case $command in
        list)
            list_projects
            ;;
        show)
            show_project "$@"
            ;;
        load)
            load_project "$@"
            ;;
        auto)
            auto_load
            ;;
        update)
            update_project "$@"
            ;;
        create)
            create_project "$@"
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            print_error "未知命令: $command"
            echo ""
            show_help
            exit 1
            ;;
    esac
}

main "$@"
