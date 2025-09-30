#!/bin/bash

# 赛博算命系统演示脚本
# 展示主要功能的使用方法

echo "🔮 赛博算命系统 (Celestial-Bun) 演示"
echo "========================================"
echo ""

# 检查二进制文件是否存在
if [[ ! -f "./celestial-bun" ]]; then
    echo "❌ 未找到 celestial-bun 可执行文件"
    echo "请先运行: ./build.sh build"
    exit 1
fi

echo "1️⃣ 查看版本信息"
echo "----------------"
./celestial-bun version --short
echo ""

echo "2️⃣ 八字计算演示"
echo "----------------"
echo "🎯 计算示例: 1990年5月15日 14:30"
./celestial-bun calculate "1990-05-15 14:30"
echo ""

echo "3️⃣ JSON格式输出"
echo "----------------"
./celestial-bun calculate "1990-05-15 14:30" --format json
echo ""

echo "4️⃣ 简化输出演示"
echo "----------------"
./celestial-bun calculate "1990-05-15 14:30" --simple
echo ""

echo "5️⃣ 不同时间格式支持"
echo "--------------------"
echo "🎯 计算示例: 1985/12/25 (圣诞节)"
./celestial-bun calculate "1985/12/25" --simple
echo ""

echo "6️⃣ 可用命令概览"
echo "----------------"
./celestial-bun --help | grep -A 10 "Available Commands:"
echo ""

echo "✅ 演示完成！"
echo ""
echo "💡 接下来您可以："
echo "   • 运行 './celestial-bun server --api-key demo' 启动Web服务"
echo "   • 运行 './celestial-bun chat \"1990-05-15 14:30\"' 进入聊天模式 (需要API key)"
echo "   • 查看 './celestial-bun [command] --help' 获取详细帮助"