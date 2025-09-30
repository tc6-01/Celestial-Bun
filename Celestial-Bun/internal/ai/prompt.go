package ai

import (
	"encoding/json"
	"fmt"
	"strings"

	"celestial-bun/internal/bazi"
)

// PromptBuilder Prompt构建器
type PromptBuilder struct{}

// NewPromptBuilder 创建Prompt构建器
func NewPromptBuilder() *PromptBuilder {
	return &PromptBuilder{}
}

// BuildFortunePrompt 构建算命分析的Prompt
func (pb *PromptBuilder) BuildFortunePrompt(analysis *bazi.BaziAnalysis, userInfo UserInfo) string {
	// 基础信息部分
	basicInfo := pb.buildBasicInfo(userInfo)

	// 八字信息部分
	baziInfo := pb.buildBaziInfo(analysis)

	// 五行分析部分
	wuxingInfo := pb.buildWuxingInfo(analysis)

	// 指导要求部分
	instructions := pb.buildFortuneInstructions(analysis)

	return fmt.Sprintf(`%s

%s

%s

%s`, basicInfo, baziInfo, wuxingInfo, instructions)
}

// BuildChatPrompt 构建聊天对话的Prompt
func (pb *PromptBuilder) BuildChatPrompt(analysis *bazi.BaziAnalysis, question string, context string) string {
	baseInfo := fmt.Sprintf(`我是专业命理师，正在为求测者提供八字咨询。

求测者八字：%s
日主：%s（%s），身%s`,
		analysis.GetBaziString(),
		analysis.DayMaster,
		bazi.WuxingMap[analysis.DayMaster],
		pb.getStrengthText(analysis.IsStrong))

	if len(analysis.MissingWuxing) > 0 {
		baseInfo += fmt.Sprintf("\n缺失五行：%s", strings.Join(analysis.MissingWuxing, "、"))
	}

	contextPart := ""
	if context != "" {
		contextPart = fmt.Sprintf("\n\n之前的对话内容：\n%s", context)
	}

	return fmt.Sprintf(`%s%s

求测者现在问："%s"

请基于八字信息给出专业、准确的回答：
1. 回答要有理有据，基于八字分析
2. 语言通俗易懂，控制在200字以内
3. 保持积极正面的态度
4. 如果问题与命理无关，请引导回到八字话题
5. 可以适当询问更多信息以提供更准确建议`, baseInfo, contextPart, question)
}

// BuildPersonalityPrompt 构建性格分析专用Prompt
func (pb *PromptBuilder) BuildPersonalityPrompt(analysis *bazi.BaziAnalysis) string {
	return fmt.Sprintf(`请根据以下八字信息，专门分析此人的性格特点：

八字：%s
日主：%s（%s五行），身%s
五行统计：木%d、火%d、土%d、金%d、水%d

分析要求：
1. 从日主%s的角度分析核心性格
2. 结合五行配置分析性格倾向
3. 考虑身强身弱对性格的影响
4. 提供3个主要性格特点，每个用1-2句话描述
5. 语言客观温和，避免极端化表述

请重点分析：
- 基本性格特征
- 处事风格
- 人际交往特点`,
		analysis.GetBaziString(),
		analysis.DayMaster,
		bazi.WuxingMap[analysis.DayMaster],
		pb.getStrengthText(analysis.IsStrong),
		analysis.WuxingCount.Wood,
		analysis.WuxingCount.Fire,
		analysis.WuxingCount.Earth,
		analysis.WuxingCount.Metal,
		analysis.WuxingCount.Water,
		analysis.DayMaster)
}

// BuildCareerPrompt 构建事业分析专用Prompt
func (pb *PromptBuilder) BuildCareerPrompt(analysis *bazi.BaziAnalysis) string {
	return fmt.Sprintf(`请根据以下八字信息，专门分析事业运势和职业建议：

八字：%s
日主：%s（%s），身%s
五行分布：木%d、火%d、土%d、金%d、水%d

请从以下角度分析：
1. 适合的职业领域和行业方向
2. 事业发展的优势和潜能
3. 需要注意的职场问题
4. 创业还是打工更适合
5. 事业发展的最佳时机

分析依据：
- 日主特性决定的工作风格
- 五行配置显示的天赋倾向
- 身强身弱对事业的影响
- 缺失五行需要的行业补充`,
		analysis.GetBaziString(),
		analysis.DayMaster,
		bazi.WuxingMap[analysis.DayMaster],
		pb.getStrengthText(analysis.IsStrong),
		analysis.WuxingCount.Wood,
		analysis.WuxingCount.Fire,
		analysis.WuxingCount.Earth,
		analysis.WuxingCount.Metal,
		analysis.WuxingCount.Water)
}

// BuildWealthPrompt 构建财运分析专用Prompt
func (pb *PromptBuilder) BuildWealthPrompt(analysis *bazi.BaziAnalysis) string {
	return fmt.Sprintf(`请根据以下八字信息，专门分析财运状况：

八字：%s
日主：%s，身%s
五行配置：木%d、火%d、土%d、金%d、水%d

财运分析要点：
1. 财运总体趋势和特点
2. 适合的理财方式和投资方向
3. 赚钱的主要途径和方式
4. 财富积累的可能性
5. 需要注意的财务风险

请结合：
- 日主强弱与财星关系
- 五行生克对财运的影响
- 八字格局决定的财运模式`,
		analysis.GetBaziString(),
		analysis.DayMaster,
		pb.getStrengthText(analysis.IsStrong),
		analysis.WuxingCount.Wood,
		analysis.WuxingCount.Fire,
		analysis.WuxingCount.Earth,
		analysis.WuxingCount.Metal,
		analysis.WuxingCount.Water)
}

// buildBasicInfo 构建基础信息部分
func (pb *PromptBuilder) buildBasicInfo(userInfo UserInfo) string {
	return fmt.Sprintf(`## 基本信息
- 姓名：%s
- 性别：%s
- 出生时间：%s`,
		pb.formatName(userInfo.Name),
		pb.formatGender(userInfo.Gender),
		userInfo.BirthTime)
}

// buildBaziInfo 构建八字信息部分
func (pb *PromptBuilder) buildBaziInfo(analysis *bazi.BaziAnalysis) string {
	return fmt.Sprintf(`## 生辰八字
年柱：%s%s
月柱：%s%s
日柱：%s%s
时柱：%s%s`,
		analysis.Bazi.Year.Tiangan, analysis.Bazi.Year.Dizhi,
		analysis.Bazi.Month.Tiangan, analysis.Bazi.Month.Dizhi,
		analysis.Bazi.Day.Tiangan, analysis.Bazi.Day.Dizhi,
		analysis.Bazi.Hour.Tiangan, analysis.Bazi.Hour.Dizhi)
}

// buildWuxingInfo 构建五行信息部分
func (pb *PromptBuilder) buildWuxingInfo(analysis *bazi.BaziAnalysis) string {
	wuxingInfo := fmt.Sprintf(`## 五行分析
木：%d个，火：%d个，土：%d个，金：%d个，水：%d个
日主：%s（%s五行）
身强身弱：%s`,
		analysis.WuxingCount.Wood,
		analysis.WuxingCount.Fire,
		analysis.WuxingCount.Earth,
		analysis.WuxingCount.Metal,
		analysis.WuxingCount.Water,
		analysis.DayMaster,
		bazi.WuxingMap[analysis.DayMaster],
		pb.getStrengthText(analysis.IsStrong))

	if len(analysis.MissingWuxing) > 0 {
		wuxingInfo += fmt.Sprintf("\n缺失五行：%s", strings.Join(analysis.MissingWuxing, "、"))
		wuxingInfo += "\n注意：缺失的五行需要在生活中有意补充"
	}

	return wuxingInfo
}

// buildFortuneInstructions 构建算命指导要求
func (pb *PromptBuilder) buildFortuneInstructions(analysis *bazi.BaziAnalysis) string {
	instructions := `## 分析要求
请从以下几个维度进行专业解读：

1. **命格特点**：分析整体命格特征，日主强弱的具体表现
2. **性格特质**：根据五行配置分析性格倾向，提供3个主要特点
3. **事业运势**：适合的职业方向、发展建议和最佳时机
4. **财运分析**：财富积累方式、理财建议和投资方向
5. **感情婚姻**：感情模式、配偶特征和婚姻运势
6. **健康提醒**：需要注意的健康方面和养生建议
7. **幸运信息**：
   - 幸运颜色：2个
   - 幸运数字：2个  
   - 幸运方位：2个
8. **开运建议**：具体的日常开运方法和注意事项

## 分析原则
- 基于八字理论，有理有据
- 语言通俗易懂，温和积极
- 避免过于消极的预测
- 每个方面用2-3句话概括
- 总字数控制在1000字以内`

	// 根据特殊情况添加额外要求
	if len(analysis.MissingWuxing) > 0 {
		instructions += fmt.Sprintf("\n\n## 特别关注\n由于缺失%s五行，请在各项建议中重点关注如何补足这些五行。",
			strings.Join(analysis.MissingWuxing, "、"))
	}

	return instructions
}

// BuildJSONPrompt 构建返回JSON格式的Prompt
func (pb *PromptBuilder) BuildJSONPrompt(analysis *bazi.BaziAnalysis, userInfo UserInfo) string {
	basePrompt := pb.BuildFortunePrompt(analysis, userInfo)

	jsonFormat := `

## 返回格式
请严格按照以下JSON格式返回分析结果：

{
  "summary": "一句话总结命格特点",
  "personality": ["性格特点1", "性格特点2", "性格特点3"],
  "career": "事业运势分析",
  "wealth": "财运分析",
  "relationship": "感情运势",
  "health": "健康提醒",
  "lucky": {
    "colors": ["颜色1", "颜色2"],
    "numbers": [数字1, 数字2],
    "directions": ["方位1", "方位2"]
  },
  "advice": "开运建议"
}`

	return basePrompt + jsonFormat
}

// 辅助方法

func (pb *PromptBuilder) formatName(name string) string {
	if name == "" {
		return "求测者"
	}
	return name
}

func (pb *PromptBuilder) formatGender(gender string) string {
	if gender == "" {
		return "未知"
	}
	return gender
}

func (pb *PromptBuilder) getStrengthText(isStrong bool) string {
	if isStrong {
		return "身强"
	}
	return "身弱"
}

// ParseJSONResponse 解析JSON格式的AI响应
func (pb *PromptBuilder) ParseJSONResponse(response string) (*FortuneResponse, error) {
	// 尝试提取JSON部分
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}") + 1

	if start == -1 || end == 0 {
		return nil, fmt.Errorf("no valid JSON found in response")
	}

	jsonStr := response[start:end]

	var result struct {
		Summary      string   `json:"summary"`
		Personality  []string `json:"personality"`
		Career       string   `json:"career"`
		Wealth       string   `json:"wealth"`
		Relationship string   `json:"relationship"`
		Health       string   `json:"health"`
		Lucky        struct {
			Colors     []string `json:"colors"`
			Numbers    []int    `json:"numbers"`
			Directions []string `json:"directions"`
		} `json:"lucky"`
		Advice string `json:"advice"`
	}

	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &FortuneResponse{
		Summary:      result.Summary,
		Personality:  result.Personality,
		Career:       result.Career,
		Wealth:       result.Wealth,
		Relationship: result.Relationship,
		Health:       result.Health,
		Lucky: LuckyInfo{
			Colors:     result.Lucky.Colors,
			Numbers:    result.Lucky.Numbers,
			Directions: result.Lucky.Directions,
		},
		Advice: result.Advice,
	}, nil
}
