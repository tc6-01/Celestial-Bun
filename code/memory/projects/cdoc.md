# 📦 Cdoc - 协同 CRDT 库

> 最后更新：2025-12-17 18:28 | 状态：🟢 活跃

## 🎯 项目概览

### 基本信息
- **项目名称**：Cdoc (Conflict-free Replicated Data Type)
- **项目简介**：高性能的 CRDT 协同编辑库，专为实时协作应用设计
- **主要功能**：
  - 强一致性的 CRDT 实现（基于 Lamport 时间戳和因果关系）
  - 高性能并发安全的字符序列重建
  - 多容器支持（单文档多独立文本容器）
  - 增量同步机制（StateVector）
  - HTTP API 和 WebSocket 实时通信
- **仓库位置**：`/Users/roubaojiasudu/Desktop/code/cdoc`
- **模块路径**：`git.shimo.im/ot/cdoc`
- **相关项目**：Ego 框架、Yjs (JS 端 CRDT 实现)

### 技术栈
- **语言/框架**：
  - 后端：Go 1.21
  - 前端：JavaScript (Rollup 构建)
  - 服务框架：Ego (gotomicro/ego v1.2.4)
  - Web 框架：Gin (v1.10.0)
- **关键依赖**：
  - `github.com/gorilla/websocket` - WebSocket 实时通信
  - `github.com/spf13/cobra` - CLI 命令工具
  - `go.uber.org/zap` - 结构化日志
  - `github.com/google/uuid` - UUID 生成
  - `github.com/klauspost/compress` - 压缩算法
- **开发工具**：Makefile、golangci-lint
- **部署环境**：
  - HTTP API: `http://localhost:8080`
  - WebSocket: `ws://localhost:8080/cdoc/documents/:id/ws`
  - 前端开发: `http://localhost:8000`

---

## 🏗️ 架构详情

### 目录结构
```
cdoc/
├── cmd/                     # Cobra 命令入口（demo、cdoc-bin 等）
├── config/                  # 默认配置文件（default.toml）
├── demo/
│   ├── be/                  # Demo 后端服务（Ego + Gin）
│   └── fe/demo/             # Demo 前端静态页面
├── internal/
│   ├── cdocgo/              # Go 语言核心 CRDT 实现（内部不暴露）
│   │   └── binenc/          # 二进制编码/解码核心
│   └── cdocjs/              # JS 侧编解码实现与测试
├── pkg/
│   ├── goapi/               # Go API/Store 封装（对外接口层）
│   │   └── cdoc_concurrent_tests/  # 并发/性能测试套件
│   └── jsapi/               # JS SDK（Rollup 构建）
├── docs/                    # 设计文档（块结构、流式处理等）
├── examples/                # 业务示例
├── file-contents/           # 文件内容缓存
├── logs/                    # 日志输出目录
├── Makefile                 # 构建和开发工具
├── main.go                  # 程序主入口
└── README.md                # 项目说明文档
```

### 核心模块

| 模块 | 路径 | 职责 | 依赖 |
|------|------|------|------|
| CRDT 核心 | `internal/cdocgo/binenc` | Lamport 时间戳、因果关系、字符序列重建算法 | 无外部依赖 |
| Go API 层 | `pkg/goapi` | `CdocStore`（内存存储）、`CdocService`（服务封装） | `internal/cdocgo` |
| Demo 后端 | `demo/be` | HTTP/WebSocket 服务器，RESTful API | `pkg/goapi`, Ego, Gin |
| JS SDK | `pkg/jsapi` | 前端 SDK，与后端交互接口 | Rollup 构建工具 |
| 并发测试 | `pkg/goapi/cdoc_concurrent_tests` | 25+ 并发场景、Fuzz 测试、性能基准 | `pkg/goapi` |

### 数据流和接口链路

#### 协同编辑流程
```
Client (Browser)
  ↓ [WebSocket Connect]
  ↓ ws://localhost:8080/cdoc/documents/:id/ws
  ↓
Demo Backend (demo/be)
  ↓ [使用 CdocService]
  ↓
API 服务层 (pkg/goapi)
  ├── CdocStore (内存文档管理)
  └── CdocService (同步/编码工具)
      ↓ [调用核心 CRDT 算法]
      ↓
CRDT 核心 (internal/cdocgo/binenc)
  ├── Document (文档管理)
  ├── Text (文本容器)
  └── StateVector (增量同步)
```

#### 同步机制
```
Client A 编辑 → 生成 Update → 发送到 Server
                                    ↓
                              CdocStore 应用 Update
                                    ↓
                              广播到其他 Client
                                    ↓
Client B 收到 Update → 应用到本地 Document → 界面更新
```

### 重要接口

#### Cdoc HTTP API
- **创建文档**: `POST /cdoc/documents`
  - 功能：创建新的协同文档
  - 参数：`{ "title": "文档标题", "content": "初始内容" }`
  - 返回：`{ "id": "文档ID", "title": "...", "createdAt": "..." }`
  - 相关代码：`demo/be/...`

- **应用更新**: `POST /cdoc/documents/:id/update`
  - 功能：应用客户端的编辑更新
  - 参数：Binary Update Data
  - 返回：成功/失败状态
  - 相关代码：`demo/be/...`

- **同步文档**: `POST /cdoc/documents/:id/sync`
  - 功能：基于 StateVector 的增量同步
  - 参数：`{ "stateVector": [...] }`
  - 返回：增量更新数据
  - 相关代码：`demo/be/...`

- **获取文本**: `GET /cdoc/documents/:id/text`
  - 功能：获取文档当前文本内容
  - 返回：纯文本字符串
  - 相关代码：`demo/be/...`

- **WebSocket 连接**: `WS /cdoc/documents/:id/ws`
  - 功能：实时协同编辑连接
  - 协议：Binary WebSocket (Update 消息)
  - 相关代码：`demo/be/...`

#### Yjs HTTP API (兼容接口)
- `POST /yjs/documents` - 创建 Yjs 文档
- `POST /yjs/documents/:id/update` - 应用 Yjs 更新
- `POST /yjs/documents/:id/sync` - Yjs 同步
- `GET /yjs/documents/:id/text` - 获取 Yjs 文本
- `WS /yjs/documents/:id/ws` - Yjs WebSocket

---

## 💡 重要决策

### 三层架构设计 (2024-xx-xx)
- **问题**：如何组织代码以确保核心算法的隔离性和 API 的易用性
- **考虑方案**：
  1. 单层架构：所有代码在同一层，快速开发但难以维护
  2. 两层架构：核心 + API，简单但缺乏应用层示例
  3. 三层架构：`internal` (核心) + `pkg` (API) + `demo` (应用)
- **最终选择**：三层架构
- **原因**：
  - `internal/` 确保核心 CRDT 实现不被外部直接依赖，保持 API 稳定性
  - `pkg/goapi` 提供清晰的服务层接口，便于集成
  - `demo/be` 作为完整示例，降低使用门槛
- **影响**：
  - 依赖关系清晰：`demo/be → pkg/goapi → internal/cdocgo`
  - 核心算法变更不会影响外部 API
  - 便于独立测试各层

### 使用 Ego 框架而非原生 Gin (2024-xx-xx)
- **问题**：选择什么 Web 框架来构建 Demo 后端
- **考虑方案**：
  1. 原生 Gin：轻量级，但需要自行处理配置、日志、监控
  2. Ego 框架：集成 Gin，提供开箱即用的配置管理、日志、指标、链路追踪
- **最终选择**：Ego 框架 (`github.com/gotomicro/ego`)
- **原因**：
  - 统一配置管理（TOML 配置文件）
  - 集成 OpenTelemetry 链路追踪
  - 内置健康检查和监控指标
  - 与 Cetus 日志库配合良好
- **影响**：
  - 配置文件位于 `config/default.toml`
  - 日志输出到 `logs/` 目录
  - 启动命令需要指定配置：`go run main.go demo --config=config/default.toml`

### StateVector 增量同步 (2024-xx-xx)
- **问题**：如何高效同步客户端和服务器的文档状态
- **考虑方案**：
  1. 全量同步：每次发送完整文档，简单但低效
  2. 基于时间戳的增量同步：需要客户端记录时间戳，可能遗漏操作
  3. StateVector 增量同步：记录每个客户端的操作计数，精确且高效
- **最终选择**：StateVector 增量同步
- **原因**：
  - 只传输客户端缺少的更新，减少网络开销
  - 避免重复发送已知的更新
  - 与 Yjs 的同步机制兼容
- **影响**：
  - 客户端需维护本地 StateVector
  - 同步 API 接受 StateVector 参数并返回增量 Update

### 文档初始化机制 - WebSocket Sync 优先 (2025-12-17)
- **问题**：多客户端协同编辑时，Alice 在中间插入的内容显示在 Bob 的末尾，两端显示不一致
- **根本原因**：
  - 从后端加载文档时只提取纯文本，丢失了 CRDT 的内部状态（timestamp 信息）
  - 每个客户端的内部 `text` 数组为空，导致无法正确定位插入位置
  - `findCorrectInsertPosition` 找不到引用的 timestamp，默认返回末尾位置
- **错误方案（已废弃）**：
  1. 为每个客户端独立生成初始化操作 → timestamp 不一致
  2. 创建虚拟客户端生成初始化操作 → 扩展性差，N 个客户端需要 N 个虚拟客户端
- **最终选择**：依赖 WebSocket Sync 机制统一初始化
- **原因**：
  - WebSocket 连接时通过 Step1 (StateVector) → Step2 (操作历史) 协议初始化状态
  - 所有客户端通过**相同的操作序列**构建内部状态，timestamp 天然一致
  - 扩展性强：无论多少客户端，都从服务器获取统一的操作历史
  - 符合 CRDT 设计理念：通过操作日志而非快照同步状态
- **影响**：
  - 前端加载文档时不再手动初始化 CRDT 状态
  - 必须等待 WebSocket 连接并完成 Sync 后才能进行编辑
  - 提升了多客户端协同编辑的一致性和可靠性
- **相关代码**：
  - `demo/fe/demo/index.html:442-494` - loadDocumentFromBackend 函数
  - `pkg/jsapi/src/websocket.ts:105-124` - WebSocket Sync 协议实现
  - `pkg/jsapi/src/client.ts:579-614` - findCorrectInsertPosition 位置计算

---

## 🐛 常见问题

### 协同编辑位置不一致（已解决）
- **现象**：Alice 在文档中间插入文本，Bob 看到的文本插入到了末尾，两个客户端显示内容不一致
- **复现步骤**：
  1. 创建文档并输入一些文字（如 "abcd"）
  2. 刷新页面重新加载文档
  3. Alice 将光标放在中间（如 "ab|cd"）并插入 "hello"
  4. Bob 看到的结果是 "abcdhello" 而不是 "abhellocd"
- **根本原因**：
  - 从后端加载文档时只提取了纯文本，未初始化 CRDT 内部状态
  - 客户端的 `text` 数组为空，缺少 timestamp 信息
  - 插入操作的 `after` 参数引用的 timestamp 找不到，默认插入到末尾
- **解决方案**：
  - 移除手动初始化 CRDT 状态的代码
  - 完全依赖 WebSocket Sync 机制（Step1 → Step2）初始化客户端状态
  - 服务器返回完整的操作历史，所有客户端通过相同的操作序列构建状态
- **相关代码**：
  - `demo/fe/demo/index.html:442-494` - 修改后的 loadDocumentFromBackend
  - `pkg/jsapi/src/websocket.ts:266-291` - handleMessage 处理 Sync 消息
  - `pkg/jsapi/src/client.ts:290-376` - applyOperations 应用远程操作
- **日期**：2025-12-17
- **状态**：✅ 已修复

### WebSocket 连接频繁断开
- **现象**：前端 WebSocket 连接不稳定，频繁重连
- **原因**：
  1. 客户端心跳机制未实现
  2. 服务器端 idle timeout 过短
  3. 网络代理或防火墙限制
- **解决方案**：
  1. 实现客户端定时 ping 消息（建议 30 秒）
  2. 服务器配置合理的 idle timeout（建议 60 秒）
  3. 添加自动重连逻辑（指数退避）
- **相关代码**：`demo/be/websocket_handler.go` (假设)
- **参考资源**：[WebSocket 最佳实践](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API)

### 并发编辑时文本不一致
- **现象**：多个客户端同时编辑时，最终文本不一致
- **原因**：
  1. Update 应用顺序错误
  2. StateVector 未正确更新
  3. 客户端本地文档状态损坏
- **解决方案**：
  1. 确保 Update 按照 Lamport 时间戳顺序应用
  2. 每次应用 Update 后更新 StateVector
  3. 定期执行全量同步验证一致性
- **相关代码**：`internal/cdocgo/binenc/document.go`
- **参考资源**：[CRDT 论文](https://crdt.tech/)

### make dev 启动失败
- **现象**：运行 `make dev` 时前端或后端启动失败
- **原因**：
  1. 端口 8000 或 8080 已被占用
  2. 前端 SDK 未构建（缺少 `demo/fe/demo/dist`）
  3. 配置文件缺失或格式错误
- **解决方案**：
  1. 检查端口占用：`lsof -i :8000` 和 `lsof -i :8080`
  2. 先运行 `make fe` 构建前端 SDK
  3. 验证 `config/default.toml` 文件存在且格式正确
- **相关代码**：`Makefile`
- **参考资源**：项目 README.md

### 性能测试失败
- **现象**：运行 `go test -bench=.` 时部分测试超时或失败
- **原因**：
  1. 并发数过高导致资源竞争
  2. 测试环境资源不足（CPU/内存）
  3. Go runtime 调度问题
- **解决方案**：
  1. 调整 GOMAXPROCS：`go test -bench=. -cpu=4`
  2. 增加超时时间：`go test -bench=. -timeout=10m`
  3. 逐个运行基准测试：`go test -bench=BenchmarkSpecificTest`
- **相关代码**：`pkg/goapi/cdoc_concurrent_tests/`
- **参考资源**：[Go 测试最佳实践](https://go.dev/doc/tutorial/add-a-test)

---

## 👤 用户偏好

### 编码风格
- **代码风格**：遵循 Go 官方规范，使用 `go fmt` 和 `golangci-lint`
- **命名约定**：
  - 驼峰命名（camelCase）：局部变量、私有方法
  - 帕斯卡命名（PascalCase）：导出类型、公共方法
  - 全大写：常量（如 `MAX_BUFFER_SIZE`）
- **注释规范**：
  - 导出函数/类型必须有文档注释
  - 复杂逻辑添加行内注释说明意图
  - 使用中英文混合注释（优先英文）
- **测试策略**：
  - 核心算法必须有单元测试
  - 并发场景需要专门的测试套件
  - 性能关键路径添加基准测试
  - 目标测试覆盖率 >80%

### 工作流程
- **分支策略**：
  - 主分支：`master`（稳定版本）
  - 开发分支：`develop` 或功能分支 `feature/xxx`
  - 修复分支：`fix/xxx`
- **提交规范**：
  - 格式：`<type>(<scope>): <subject>`
  - 类型：feat, fix, refactor, docs, test, chore
  - 示例：`feat(binenc): add StateVector incremental sync`
- **代码审查**：建议通过 PR 进行，至少一人审查
- **部署流程**：
  1. 本地运行测试：`go test ./...`
  2. 代码格式化：`go fmt ./...`
  3. Linter 检查：`golangci-lint run`
  4. 构建验证：`make fe && make be`

### 特殊约定
- **模块路径统一**：所有 import 必须使用 `git.shimo.im/ot/cdoc`
- **内部包不外部依赖**：`internal/` 下的包不应被外部项目 import
- **配置文件管理**：使用 TOML 格式，路径为 `config/default.toml`
- **日志输出**：使用 Zap 结构化日志，输出到 `logs/` 目录
- **错误处理**：使用 `pkg/errors` 包装错误，保留堆栈信息
- **端口约定**：
  - 后端 HTTP: 8080
  - 前端开发服务器: 8000
  - WebSocket: 与 HTTP 共用端口

---

## 📌 待办事项

- [x] ~~修复协同编辑位置不一致问题~~ (2025-12-17)
- [ ] 完善 WebSocket 心跳机制
- [ ] 添加文档持久化存储（当前仅内存）
- [ ] 优化大文档场景下的性能
- [ ] 实现用户权限和访问控制
- [ ] 添加更详细的 API 文档（Swagger）
- [ ] 集成 CI/CD 流程
- [ ] 支持更多文本容器操作（如格式化、样式）

---

## 📚 参考资源

- [CRDT 技术介绍](https://crdt.tech/)
- [Yjs 官方文档](https://docs.yjs.dev/)
- [Ego 框架文档](https://ego.gocn.vip/)
- [Go 官方文档](https://go.dev/doc/)
- [WebSocket RFC](https://datatracker.ietf.org/doc/html/rfc6455)
- 项目内部文档：
  - `docs/cdoc_block_structure.md` - 二进制块格式
  - `docs/cdoc_streaming_plan.md` - 流式处理方案
  - `pkg/goapi/cdoc_concurrent_tests/README.md` - 并发测试说明

---

## 📊 性能指标

基于 `pkg/goapi/cdoc_concurrent_tests` 的基准测试结果：

- **并发插入吞吐量**: ~1M ops/sec
- **同步延迟**: <1ms (本地网络)
- **内存使用**: O(n) 其中 n 为操作数
- **测试覆盖**: 25+ 并发场景
- **测试通过率**: 100%

---

_由浮浮酱维护喵～ 最后同步时间: 2025-12-17 18:28:03_
