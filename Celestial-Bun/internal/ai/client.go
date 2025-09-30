package ai

import (
	"context"
	"fmt"

	"celestial-bun/internal/bazi"

	"github.com/sashabaranov/go-openai"
)

// Client AI客户端
type Client struct {
	client *openai.Client
}

// FortuneRequest 算命请求
type FortuneRequest struct {
	Analysis *bazi.BaziAnalysis `json:"analysis"`
	UserInfo UserInfo           `json:"user_info"`
	Question string             `json:"question,omitempty"` // 用于聊天
	Context  string             `json:"context,omitempty"`  // 上下文
}

// UserInfo 用户信息
type UserInfo struct {
	Name      string `json:"name"`
	Gender    string `json:"gender"`
	BirthTime string `json:"birth_time"`
}

// FortuneResponse 算命响应
type FortuneResponse struct {
	Summary      string    `json:"summary"`
	Personality  []string  `json:"personality"`
	Career       string    `json:"career"`
	Wealth       string    `json:"wealth"`
	Relationship string    `json:"relationship"`
	Health       string    `json:"health"`
	Lucky        LuckyInfo `json:"lucky"`
	Advice       string    `json:"advice"`
	ChatResponse string    `json:"chat_response,omitempty"` // 聊天回复
}

// LuckyInfo 幸运信息
type LuckyInfo struct {
	Colors     []string `json:"colors"`
	Numbers    []int    `json:"numbers"`
	Directions []string `json:"directions"`
}

// NewClient 创建AI客户端
func NewClient(apiKey string) *Client {
	client := openai.NewClient(apiKey)
	return &Client{
		client: client,
	}
}

// GenerateFortune 生成算命内容
func (c *Client) GenerateFortune(ctx context.Context, req *FortuneRequest) (*FortuneResponse, error) {
	prompt := c.buildFortunePrompt(req)

	resp, err := c.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: openai.GPT4,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: c.getSystemPrompt(),
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			MaxTokens:   1500,
			Temperature: 0.8,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to generate fortune: %w", err)
	}

	// 解析响应
	content := resp.Choices[0].Message.Content
	return c.parseFortuneResponse(content), nil
}

// ChatResponse 聊天回复
func (c *Client) ChatResponse(ctx context.Context, req *FortuneRequest) (string, error) {
	prompt := c.buildChatPrompt(req)

	resp, err := c.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: openai.GPT4,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: c.getChatSystemPrompt(),
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			MaxTokens:   800,
			Temperature: 0.7,
		},
	)

	if err != nil {
		return "", fmt.Errorf("failed to generate chat response: %w", err)
	}

	return resp.Choices[0].Message.Content, nil
}

// getSystemPrompt 获取系统提示词
func (c *Client) getSystemPrompt() string {
	return `你是一位资深的命理大师，精通生辰八字、五行学说和传统命理学。
你的任务是根据用户的生辰八字提供专业、准确、积极的命理分析。

请遵循以下原则：
1. 分析要专业且有依据，基于八字的天干地支和五行关系
2. 语言要通俗易懂，避免过于深奥的术语
3. 保持积极正面的态度，即使指出不足也要给出改善建议
4. 分析要全面，涵盖性格、事业、财运、感情、健康等方面
5. 提供实用的开运建议和注意事项

输出格式要清晰，分段明确，每个方面用2-3句话概括。`
}

// getChatSystemPrompt 获取聊天系统提示词
func (c *Client) getChatSystemPrompt() string {
	return `你是一位专业的命理师，正在为用户提供八字咨询服务。
根据用户的八字信息回答他们的问题，保持专业、友善的态度。

回答原则：
1. 基于八字信息给出专业解答
2. 如果问题与命理无关，友善地引导回到八字话题
3. 回答要简洁明了，控制在200字以内
4. 保持积极正面的语调
5. 可以适当询问更多细节以提供更准确的建议`
}

// buildFortunePrompt 构建算命提示词
func (c *Client) buildFortunePrompt(req *FortuneRequest) string {
	analysis := req.Analysis
	userInfo := req.UserInfo

	prompt := fmt.Sprintf(`请根据以下生辰八字信息进行详细解读：

## 基本信息
- 姓名：%s
- 性别：%s  
- 出生时间：%s

## 生辰八字
年柱：%s%s
月柱：%s%s
日柱：%s%s
时柱：%s%s

## 五行分析
木：%d个，火：%d个，土：%d个，金：%d个，水：%d个
日主：%s（%s）
身强身弱：%s`,
		userInfo.Name,
		userInfo.Gender,
		userInfo.BirthTime,
		analysis.Bazi.Year.Tiangan, analysis.Bazi.Year.Dizhi,
		analysis.Bazi.Month.Tiangan, analysis.Bazi.Month.Dizhi,
		analysis.Bazi.Day.Tiangan, analysis.Bazi.Day.Dizhi,
		analysis.Bazi.Hour.Tiangan, analysis.Bazi.Hour.Dizhi,
		analysis.WuxingCount.Wood,
		analysis.WuxingCount.Fire,
		analysis.WuxingCount.Earth,
		analysis.WuxingCount.Metal,
		analysis.WuxingCount.Water,
		analysis.DayMaster,
		bazi.WuxingMap[analysis.DayMaster],
		c.getStrengthText(analysis.IsStrong))

	if len(analysis.MissingWuxing) > 0 {
		prompt += fmt.Sprintf("\n缺失五行：%v", analysis.MissingWuxing)
	}

	prompt += `

请从以下几个维度进行解读：
1. **命格特点**：分析日主强弱，整体命格特征
2. **性格特质**：根据五行配置分析性格倾向（提供3个主要特点）
3. **事业运势**：适合的职业方向和发展建议
4. **财运分析**：财富积累的可能性和方式
5. **感情婚姻**：感情模式和婚姻运势
6. **健康提醒**：需要注意的健康方面
7. **幸运信息**：幸运颜色（2个）、数字（2个）、方位（2个）
8. **开运建议**：日常生活中的开运方法

请用通俗易懂、温和积极的语言进行解读，避免过于消极的预测。总字数控制在1000字以内。`

	return prompt
}

// buildChatPrompt 构建聊天提示词
func (c *Client) buildChatPrompt(req *FortuneRequest) string {
	analysis := req.Analysis

	prompt := fmt.Sprintf(`我是命理师，已知求测者八字：%s
日主：%s，身%s`,
		analysis.GetBaziString(),
		analysis.DayMaster,
		c.getStrengthText(analysis.IsStrong))

	if req.Context != "" {
		prompt += fmt.Sprintf("\n之前的分析内容：%s", req.Context)
	}

	prompt += fmt.Sprintf(`

现在求测者问："%s"

请基于八字信息，用专业但易懂的语言回答，控制在200字以内。
如果问题与命理无关，请引导回到八字相关话题。`, req.Question)

	return prompt
}

// parseFortuneResponse 解析算命响应（简化版本）
func (c *Client) parseFortuneResponse(content string) *FortuneResponse {
	// 这里应该实现更复杂的解析逻辑，或者让AI直接返回JSON格式
	// 为简化，先返回基本结构
	return &FortuneResponse{
		Summary:      "根据八字分析的命格特点...",
		Personality:  []string{"性格特点1", "性格特点2", "性格特点3"},
		Career:       content, // 暂时将全部内容放在这里
		Wealth:       "财运分析...",
		Relationship: "感情运势...",
		Health:       "健康提醒...",
		Lucky: LuckyInfo{
			Colors:     []string{"绿色", "蓝色"},
			Numbers:    []int{3, 8},
			Directions: []string{"东方", "北方"},
		},
		Advice: "开运建议...",
	}
}

// getStrengthText 获取身强身弱文本
func (c *Client) getStrengthText(isStrong bool) string {
	if isStrong {
		return "身强"
	}
	return "身弱"
}
