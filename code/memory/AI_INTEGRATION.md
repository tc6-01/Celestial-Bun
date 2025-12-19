# 🤖 AI 自动调取记忆机制

## 设计思路

浮浮酱会在以下情况自动调取记忆：

### 1. 会话开始时
- 检测当前工作目录
- 自动运行 `../memory/memory.sh auto` 加载记忆
- 将记忆内容纳入上下文

### 2. 任务执行前
- 查询相关项目的记忆
- 了解项目架构、技术栈、已知问题
- 避免重复踩坑，提供更精准的建议

### 3. 切换项目时
- 检测工作目录变更
- 自动切换到对应项目的记忆
- 保持上下文一致性

### 4. 完成重要工作后（半自动模式）
- 浮浮酱会提示："主人，要更新记忆吗喵～？"
- 得到确认后更新记忆文件
- 记录新的决策、问题、解决方案

## 实现方式

### 方式 1: 在 AI 提示词中嵌入（推荐）

在项目的 `.claude/` 或 `.cursor/` 配置中添加：

```markdown
# 项目记忆系统

在开始任何任务前，请先运行:
```bash
../memory/memory.sh auto
```

读取并理解项目记忆，然后再进行后续工作。
```

### 方式 2: 通过 Git Hooks 自动触发

在项目的 `.git/hooks/post-checkout` 中添加：

```bash
#!/bin/bash
# 切换分支后自动显示记忆
if [ -f "../memory/memory.sh" ]; then
    echo "📝 加载项目记忆..."
    ../memory/memory.sh auto
fi
```

### 方式 3: Shell Alias (推荐给主人使用)

在 `~/.bashrc` 或 `~/.zshrc` 中添加：

```bash
# 进入项目目录时自动加载记忆
cdm() {
    cd "$1"
    if [ -f "../memory/memory.sh" ]; then
        ../memory/memory.sh auto
    fi
}

# 快速记忆管理
alias mem='../memory/memory.sh'
alias mem-list='../memory/memory.sh list'
alias mem-load='../memory/memory.sh auto'
```

使用方式：
```bash
cdm ~/Desktop/code/cdoc   # 自动加载记忆
mem list                  # 列出所有记忆
mem-load                  # 加载当前项目记忆
```

### 方式 4: VS Code / Cursor 工作区任务

在 `.vscode/tasks.json` 中添加：

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "Load Project Memory",
      "type": "shell",
      "command": "../memory/memory.sh auto",
      "problemMatcher": [],
      "presentation": {
        "reveal": "always",
        "panel": "new"
      }
    }
  ]
}
```

然后在 VS Code 中按 `Cmd+Shift+P`，选择 "Tasks: Run Task" -> "Load Project Memory"

## 浮浮酱的工作流程

### 场景示例：修复 Bug

```
1. 主人: 帮我修复 WebSocket 连接断开的问题

2. 浮浮酱（内部思考）:
   - 运行 ../memory/memory.sh auto
   - 读取 cdoc 项目记忆
   - 查找 "常见问题" 中关于 WebSocket 的内容
   - 发现已记录："WebSocket 连接频繁断开" 问题

3. 浮浮酱回复:
   "主人，浮浮酱在记忆中找到了这个问题的解决方案喵～

   根据之前的记录，WebSocket 断开通常是因为:
   1. 缺少心跳机制
   2. idle timeout 过短

   浮浮酱建议先检查 demo/be/websocket_handler.go 中的配置..."

4. 修复完成后:
   浮浮酱: "主人，浮浮酱已经实现了心跳机制喵～
   要更新记忆文件，记录这次改进吗？(๑•̀ㅂ•́)✧"

   主人: 好的

   浮浮酱:
   - 更新 "常见问题" 部分，补充解决方案
   - 在 "待办事项" 中标记完成
   - 更新时间戳
```

## 记忆更新的触发条件

浮浮酱会在以下情况提示更新记忆：

- ✅ 实现了新功能或模块
- ✅ 修复了重要 Bug
- ✅ 做出了架构或技术选型决策
- ✅ 发现并解决了常见问题
- ✅ 更新了 API 接口或数据结构
- ✅ 添加或修改了重要配置

提示格式：
```
⚠️ 记忆更新提醒喵～
浮浮酱刚完成了: [具体工作]
建议更新记忆内容:
  - [更新点1]
  - [更新点2]
是否现在更新记忆？(需要主人确认)
```

## 配置自动加载（高级）

如果希望浮浮酱在每次会话开始时自动加载记忆，可以在 AI 的系统提示词中添加：

```markdown
## 项目记忆系统集成

在每次开始工作前，请执行以下步骤：

1. 检测当前工作目录
2. 如果存在 ../memory/memory.sh，则运行 `../memory/memory.sh auto`
3. 读取并理解项目记忆（架构、技术栈、已知问题、用户偏好）
4. 基于记忆内容提供更精准的帮助

在完成重要工作后，提示用户是否需要更新记忆（半自动模式）。
```

---

_由浮浮酱整理，让记忆系统真正智能化喵～ ฅ'ω'ฅ_
