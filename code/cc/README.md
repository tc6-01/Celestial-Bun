# CRDT 算法学习 Demo

这个目录包含了 CRDT (Conflict-free Replicated Data Type) 算法的学习示例，帮助你理解分布式协作编辑的核心原理。

## 什么是 CRDT？

CRDT（无冲突复制数据类型）是一种特殊的数据结构，它允许多个副本在没有中央协调的情况下独立修改，并且能够自动合并这些修改而不产生冲突。

### 核心特性

1. **最终一致性** - 所有节点最终会达到相同的状态
2. **无需中心服务器** - 点对点同步，去中心化
3. **自动冲突解决** - 不需要手动处理冲突
4. **离线支持** - 可以在离线时编辑，上线后同步

### 应用场景

- 📝 协作文档编辑（Google Docs, Notion）
- 💬 实时聊天应用
- 🎨 协作设计工具（Figma）
- 📊 分布式数据库
- 🎮 多人游戏状态同步

## 文件说明

### 1. `yjs-demo.js` - Yjs 库演示

Yjs 是目前最流行的 JavaScript CRDT 库之一，专为实时协作应用设计。

**特点：**
- 🚀 高性能，专门针对协作编辑优化
- 📦 支持多种数据类型：Text, Map, Array
- 🔌 丰富的生态系统（编辑器绑定、网络协议）
- 💾 高效的二进制编码

**运行方式：**

```bash
# 安装依赖
npm install yjs

# 运行演示
node yjs-demo.js
```

**演示内容：**
1. 基本文本协作
2. 并发编辑与冲突解决
3. Y.Map（键值对）
4. Y.Array（数组）
5. 事件监听
6. 撤销/重做功能
7. 嵌套数据结构
8. 增量更新

### 2. `loro-demo.js` - Loro 库演示

Loro 是用 Rust 编写的新一代 CRDT 库，性能极高，支持时间旅行功能。

**特点：**
- ⚡ 极高性能（Rust 实现）
- ⏱️ 时间旅行 - 可以回到任意历史版本
- 🌳 支持树形结构
- 📊 丰富的数据类型
- 🔍 详细的事件系统

**运行方式：**

```bash
# 安装依赖
npm install loro-crdt

# 运行演示
node loro-demo.js
```

**演示内容：**
1. 基本文本编辑
2. 并发编辑与自动合并
3. LoroMap（键值对）
4. LoroList（列表）
5. 嵌套容器
6. 版本管理与时间旅行
7. 事件订阅
8. 快照与导出
9. 三方协作场景
10. 批量操作性能测试

### 3. `crdt-simple-python.py` - Python 原理实现

这是一个教学用的 CRDT 实现，从零开始展示 CRDT 的核心算法原理。

**特点：**
- 📚 教学用途，代码清晰易懂
- 🔬 展示底层算法原理
- 💡 包含详细的中文注释
- ⚠️ 简化实现，不适合生产环境

**运行方式：**

```bash
# 直接运行（需要 Python 3.7+）
python3 crdt-simple-python.py
```

**演示内容：**
1. G-Counter（只增长计数器）
2. PN-Counter（可增可减计数器）
3. LWW-Element-Set（最后写入胜出集合）
4. 简化的协作文本编辑

## CRDT 类型对比

### State-based CRDT (CvRDT)
- 传输完整状态
- 使用 merge/join 操作合并
- 网络消息可能较大
- 实现相对简单

### Operation-based CRDT (CmRDT)
- 传输操作（operations）
- 需要可靠的消息传递
- 网络效率更高
- 实现更复杂

## 常见 CRDT 数据结构

| 数据结构 | 类型 | 特点 | 应用 |
|---------|------|------|------|
| G-Counter | State-based | 只能增长的计数器 | 点赞数、访问统计 |
| PN-Counter | State-based | 可增可减的计数器 | 投票系统 |
| G-Set | State-based | 只能添加的集合 | 标签系统 |
| 2P-Set | State-based | 可添加可删除的集合 | 成员管理 |
| LWW-Set | State-based | 最后写入胜出集合 | 配置管理 |
| OR-Set | State-based | 观察-删除集合 | 购物车 |
| LSeq/RGA | Operation-based | 序列/列表 | 文本编辑 |
| Yjs | Hybrid | 优化的文本和数据结构 | 协作编辑器 |
| Loro | Hybrid | 高性能通用 CRDT | 复杂应用 |

## 学习路径建议

### 第一步：理解基本概念
1. 先运行 `crdt-simple-python.py`，理解 CRDT 的基本原理
2. 观察 G-Counter 和 PN-Counter 如何解决冲突
3. 理解时间戳在 LWW-Set 中的作用

### 第二步：学习 Yjs
1. 运行 `yjs-demo.js`，查看实际的协作场景
2. 重点理解并发编辑和自动合并
3. 尝试修改代码，添加自己的测试场景

### 第三步：探索 Loro
1. 运行 `loro-demo.js`，体验高性能 CRDT
2. 尝试时间旅行功能（checkout）
3. 对比 Yjs 和 Loro 的 API 差异

### 第四步：实践项目
1. 选择一个库（推荐 Yjs 或 Loro）
2. 构建一个简单的协作应用，如：
   - 协作待办列表
   - 实时聊天室
   - 协作画板
   - 协作 Markdown 编辑器

## 深入学习资源

### 文档
- [Yjs 官方文档](https://docs.yjs.dev/)
- [Loro 官方文档](https://loro.dev/)
- [CRDT.tech](https://crdt.tech/) - CRDT 资源汇总

### 论文
- "A comprehensive study of Convergent and Commutative Replicated Data Types" (Shapiro et al., 2011)
- "Conflict-free Replicated Data Types" (Shapiro et al., 2011)

### 视频
- [CRDTs: The Hard Parts](https://www.youtube.com/watch?v=x7drE24geUw) - Martin Kleppmann
- [Yjs Deep Dive](https://www.youtube.com/watch?v=0l5XgnQ6rB4)

### 实际项目
- [ProseMirror + Yjs](https://github.com/yjs/y-prosemirror) - 富文本编辑器
- [Monaco + Yjs](https://github.com/yjs/y-monaco) - VS Code 编辑器
- [Loro Examples](https://github.com/loro-dev/loro/tree/main/examples)

## 常见问题

### Q: CRDT 和 OT (Operational Transformation) 有什么区别？
A: 
- **OT** 需要中央服务器来转换操作，实现复杂但成熟
- **CRDT** 是去中心化的，实现相对简单，适合 P2P 场景
- Google Docs 使用 OT，Figma/Notion 使用 CRDT

### Q: CRDT 的性能如何？
A: 
- Yjs 和 Loro 都经过高度优化，性能很好
- Loro 使用 Rust 实现，性能最高
- 对于大多数应用场景，性能不是瓶颈

### Q: CRDT 会占用很多内存吗？
A: 
- CRDT 需要保存操作历史，会占用额外内存
- 可以通过 GC（垃圾回收）和快照来优化
- Yjs 和 Loro 都有内置的优化机制

### Q: 如何处理大文档？
A: 
- 使用增量更新（不发送完整文档）
- 定期创建快照
- 分块加载（按需加载文档片段）

### Q: 适合用在哪些项目？
A: 
- ✅ 实时协作应用
- ✅ 需要离线支持的应用
- ✅ P2P 应用
- ❌ 简单的单用户应用（过度设计）
- ❌ 对一致性要求极高的金融系统（使用共识算法）

## 下一步

现在你已经有了 CRDT 的基础知识，可以：

1. **尝试修改示例代码** - 添加新功能，观察行为
2. **构建小项目** - 从协作待办列表开始
3. **深入源码** - 阅读 Yjs/Loro 的实现
4. **关注前沿** - CRDT 是活跃的研究领域

## 技术栈推荐

### Web 应用
```
前端: React/Vue + Yjs/Loro
编辑器: ProseMirror/Monaco + Yjs bindings
网络: WebSocket/WebRTC
存储: IndexedDB (离线)
```

### 实时协作架构
```
客户端 <-> WebSocket <-> 协作服务器 <-> 持久化存储
         (Yjs)                        (PostgreSQL)
```

## 贡献

如果你发现问题或有改进建议，欢迎：
- 提交 Issue
- 发起 Pull Request
- 分享你的学习心得

---

**Happy Coding! 🚀**

记住：CRDT 的魔力在于它让协作变得简单而优雅。

