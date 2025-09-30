# 赛博算命系统 (Celestial-Bun)

一个基于Go语言实现的现代化赛博算命系统，集成生辰八字计算、AI算命分析和聊天问答功能。

## ✨ 核心功能

### 🔮 八字计算
- **精准算法**：基于传统天干地支系统的八字计算
- **五行分析**：自动统计五行分布，识别缺失五行
- **身强身弱**：智能判断日主强弱
- **完整信息**：年柱、月柱、日柱、时柱完整计算

### 🤖 AI算命分析
- **OpenAI集成**：使用 `github.com/sashabaranov/go-openai` 库
- **专业Prompt**：精心设计的prompt模板，确保专业性
- **多维度分析**：性格、事业、财运、感情、健康全方位解读
- **个性化建议**：基于八字特点的开运建议

### 💬 智能问答
- **上下文对话**：支持连续对话，记忆之前分析内容
- **专业回答**：基于八字信息的针对性回答
- **话题引导**：自动引导非命理话题回到八字相关内容

### 📊 数据管理
- **SQLite数据库**：轻量级本地数据存储
- **用户管理**：用户信息和八字记录关联
- **历史记录**：保存算命报告和聊天记录
- **API统计**：跟踪API使用情况和成本

## 🏠 项目结构

```
Celestial-Bun/
├── cmd/
│   ├── celestial-bun/      # Cobra CLI主程序
│   │   ├── main.go         # 根命令
│   │   ├── server.go       # Web服务器命令
│   │   ├── calculate.go    # 八字计算命令
│   │   ├── chat.go         # 交互式聊天命令
│   │   └── version.go      # 版本信息命令
│   └── test/           # 测试程序
├── internal/
│   ├── config/         # 配置管理
│   ├── bazi/           # 八字计算核心逻辑
│   ├── ai/             # AI集成和Prompt构建
│   ├── models/         # 数据库模型
│   ├── db/             # 数据库操作
│   └── handler/        # HTTP处理器
├── pkg/
│   └── utils/          # 工具函数
├── build.sh            # 构建脚本
├── go.mod
└── README.md
```

## 🚀 快速开始

### 环境要求
- Go 1.19+
- SQLite

### 安装依赖
```bash
go mod tidy
```

### 构建项目
```bash
# 使用构建脚本 (推荐)
./build.sh build

# 或手动构建
go build -o celestial-bun cmd/celestial-bun/*.go
```

### 使用方法

#### 查看帮助
```bash
./celestial-bun --help
```

#### 计算八字
```bash
# 基础计算
./celestial-bun calculate "1990-05-15 14:30"

# JSON格式输出
./celestial-bun calculate "1990-05-15 14:30" --format json

# 详细分析
./celestial-bun calculate "1990-05-15 14:30" --analysis
```

#### 启动Web服务
```bash
# 使用环境变量
export OPENAI_API_KEY="your-api-key"
./celestial-bun server

# 或使用命令行参数
./celestial-bun server --api-key "your-api-key" --port 8080
```

#### 交互式聊天
```bash
# 直接进入聊天
./celestial-bun chat "1990-05-15 14:30" --name "张三"

# 先生成报告再聊天
./celestial-bun chat "1990-05-15 14:30" --fortune
```

#### 查看版本
```bash
./celestial-bun version
```

## 📖 核心实现

### 八字计算示例
```go
calculator := bazi.NewCalculator()
birthTime := time.Date(1990, 5, 15, 14, 30, 0, 0, time.UTC)
analysis, err := calculator.Calculate(birthTime)

// 输出: 庚午 甲午 庚辰 癸未
fmt.Println("八字:", analysis.GetBaziString())
// 输出: 庚 (金)
fmt.Println("日主:", analysis.DayMaster, "(", bazi.WuxingMap[analysis.DayMaster], ")")
```

### AI调用示例
```go
aiClient := ai.NewClient("your-openai-api-key")
request := &ai.FortuneRequest{
    Analysis: analysis,
    UserInfo: ai.UserInfo{
        Name:      "张三",
        Gender:    "男",
        BirthTime: "1990年5月15日 14:30",
    },
}

response, err := aiClient.GenerateFortune(context.Background(), request)
```

### Prompt构建示例
```go
promptBuilder := ai.NewPromptBuilder()
prompt := promptBuilder.BuildFortunePrompt(analysis, userInfo)
chatPrompt := promptBuilder.BuildChatPrompt(analysis, "我适合什么职业？", "")
```

## 🎯 设计特点

### 八字计算算法
1. **年柱计算**：基于1984年甲子年为基准的循环算法
2. **月柱计算**：年干起月法，考虑节气影响
3. **日柱计算**：基于万年历的天数计算
4. **时柱计算**：日干起时法，根据时辰确定地支

### Prompt工程
1. **分层设计**：基础信息 + 八字分析 + 具体要求
2. **专业性**：基于传统命理学理论构建
3. **可读性**：通俗易懂的语言表达
4. **积极性**：避免消极预测，提供建设性建议

### 数据库设计
1. **用户表**：基础用户信息
2. **八字记录表**：详细的八字和五行信息
3. **算命报告表**：AI生成的分析结果
4. **聊天会话表**：对话历史管理
5. **API使用表**：成本和使用统计

## 🔧 技术栈

- **语言**：Go 1.19+
- **数据库**：SQLite + GORM
- **AI服务**：OpenAI GPT-4
- **HTTP框架**：标准库 (可扩展为Gin)

## 📋 数据模型

### 八字分析结果
```go
type BaziAnalysis struct {
    Bazi         Bazi        `json:"bazi"`
    WuxingCount  WuxingCount `json:"wuxing_count"`
    DayMaster    string      `json:"day_master"`
    IsStrong     bool        `json:"is_strong"`
    MissingWuxing []string   `json:"missing_wuxing"`
}
```

### AI响应格式
```go
type FortuneResponse struct {
    Summary      string    `json:"summary"`
    Personality  []string  `json:"personality"`
    Career       string    `json:"career"`
    Wealth       string    `json:"wealth"`
    Relationship string    `json:"relationship"`
    Health       string    `json:"health"`
    Lucky        LuckyInfo `json:"lucky"`
    Advice       string    `json:"advice"`
}
```

## 🎨 特色功能

### 智能Prompt构建
- **场景化模板**：算命分析、聊天对话、专项分析
- **动态调整**：根据五行缺失自动调整重点
- **上下文感知**：记忆对话历史，保持一致性

### 专业八字分析
- **传统理论**：基于正统命理学原理
- **现代表达**：用现代语言解释传统概念
- **全面覆盖**：性格、事业、财运、感情、健康

### 灵活的扩展性
- **模块化设计**：各功能模块独立，易于扩展
- **接口抽象**：支持多种AI服务商
- **配置化**：Prompt模板可配置调整

## 🔮 未来规划

- [ ] Web界面实现
- [ ] 更多AI模型支持
- [ ] 复杂八字分析算法
- [ ] 用户认证系统
- [ ] 付费功能集成
- [ ] 移动端适配

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交Issue和Pull Request！