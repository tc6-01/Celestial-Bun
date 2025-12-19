# 🎯 快速使用指南

## 浮浮酱如何使用记忆系统

### 1. 自动加载记忆（推荐）

当主人在某个项目目录下工作时，浮浮酱可以运行：

```bash
../memory/memory.sh auto
```

这会自动检测当前项目并加载对应的记忆喵～

### 2. 手动加载指定项目记忆

```bash
../memory/memory.sh load cdoc
```

### 3. 查看所有项目

```bash
../memory/memory.sh list
```

### 4. 为新项目创建记忆

```bash
../memory/memory.sh create app-api
```

### 5. 提示更新记忆（半自动模式）

当浮浮酱完成重要工作后，可以提醒主人：

```bash
../memory/memory.sh update cdoc
```

## 在 AI 会话中的使用流程

### 场景 1: 会话开始时
```
主人: 帮我优化一下 cdoc 的性能

浮浮酱:
1. 运行 ../memory/memory.sh auto 或 ../memory/memory.sh load cdoc
2. 读取项目记忆（架构、技术栈、已知问题等）
3. 基于记忆提供更精准的建议
```

### 场景 2: 完成重要工作后
```
浮浮酱:
主人，浮浮酱刚完成了 WebSocket 心跳机制的实现喵～
是否需要更新 cdoc 项目的记忆？(๑•̀ㅂ•́)✧

主人: 好的

浮浮酱:
1. 读取当前记忆文件
2. 在 "常见问题" 部分更新 WebSocket 相关内容
3. 在 "待办事项" 中标记完成
4. 更新 "最后同步时间"
```

### 场景 3: 切换到新项目
```
主人: 现在去 app-api 项目看看

浮浮酱:
1. 运行 ../memory/memory.sh auto （检测到 app-api）
2. 如果记忆存在，加载并了解项目
3. 如果不存在，提示: "主人，浮浮酱还没有 app-api 的记忆呢，要创建一个吗喵～？"
```

## 记忆文件的手动编辑

记忆文件都是标准的 Markdown 格式，主人可以随时手动编辑：

```bash
# 在 VS Code 中打开
code ../memory/projects/cdoc.md

# 在 Vim 中打开
vim ../memory/projects/cdoc.md
```

## 配置文件说明

`../memory/config.json` 包含：
- 项目路径映射
- 更新模式配置（semi-auto）
- 用户偏好设置

可以根据需要调整配置喵～

---

_由浮浮酱整理，希望能帮助更好地为主人服务喵～ ฅ'ω'ฅ_
