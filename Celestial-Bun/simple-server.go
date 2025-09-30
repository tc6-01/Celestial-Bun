package main
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"celestial-bun/internal/bazi"
)

func main() {
	// 创建Gin引擎
	r := gin.Default()

	// 配置静态文件服务
	r.Static("/static", "./web/static")

	// 主页路由
	r.GET("/", homeHandler)
	
	// 前端应用页面
	r.GET("/app", appHandler)

	// API路由
	api := r.Group("/api/v1")
	{
		api.POST("/calculate", calculateBaziHandler)
		api.POST("/chat", chatHandler)
	}

	log.Println("服务器启动在 http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// 主页处理器
func homeHandler(c *gin.Context) {
	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>赛博算命系统</title>
    <style>
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; 
            max-width: 900px; 
            margin: 0 auto; 
            padding: 20px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            min-height: 100vh;
            text-align: center;
        }
        .header h1 { font-size: 3em; margin-bottom: 20px; text-shadow: 2px 2px 4px rgba(0,0,0,0.5); }
        .app-btn {
            display: inline-block;
            padding: 16px 32px;
            background: rgba(255,255,255,0.2);
            color: white;
            text-decoration: none;
            border-radius: 10px;
            font-size: 18px;
            font-weight: 600;
            transition: all 0.3s ease;
            margin-top: 30px;
        }
        .app-btn:hover {
            background: rgba(255,255,255,0.3);
            transform: translateY(-2px);
        }
    </style>
</head>
<body>
    <div class="header">
        <h1>🔮 玄学工坊</h1>
        <p>AI命理解读系统</p>
        <a href="/app" class="app-btn">进入应用</a>
    </div>
</body>
</html>`
	
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html)
}

// 前端应用页面处理器
func appHandler(c *gin.Context) {
	c.File("./web/templates/index.html")
}

// 八字计算处理器
func calculateBaziHandler(c *gin.Context) {
	var req struct {
		BirthTime string `json:"birth_time" binding:"required"`
		Name      string `json:"name,omitempty"`
		Gender    string `json:"gender,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析时间
	birthTime, err := time.Parse("2006-01-02 15:04", req.BirthTime)
	if err != nil {
		if birthTime, err = time.Parse("2006-01-02", req.BirthTime); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "时间格式错误，请使用 YYYY-MM-DD HH:MM 或 YYYY-MM-DD"})
			return
		}
		birthTime = birthTime.Add(12 * time.Hour)
	}

	// 计算八字
	calculator := bazi.NewCalculator()
	analysis, err := calculator.Calculate(birthTime)
	if err != nil {
		log.Printf("calculate bazi failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "八字计算失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "success",
		"data": analysis,
	})
}

// 聊天处理器
func chatHandler(c *gin.Context) {
	var req struct {
		BirthTime string `json:"birth_time" binding:"required"`
		Question  string `json:"question" binding:"required"`
		Name      string `json:"name,omitempty"`
		Gender    string `json:"gender,omitempty"`
		Context   string `json:"context,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 简单的AI回复模拟
	response := generateMockAIResponse(req.Question, req.Name, req.Gender)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "success",
		"data": gin.H{
			"question": req.Question,
			"response": response,
		},
	})
}

// 模拟AI回复
func generateMockAIResponse(question, name, gender string) string {
	responses := []string{
		"根据您的八字分析，您是一个聪明而有才华的人。",
		"从命理角度来看，您在事业方面有很好的发展潜力。",
		"您的性格特点显示出坚韧不拔的品质，这对您的人生很有帮助。",
		"建议您在做重要决定时多考虑时机，把握好人生的节奏。",
		"您的感情运势整体良好，建议保持开放的心态。",
	}
	
	if len(responses) > 0 {
		return responses[len(question)%len(responses)]
	}
	
	return "感谢您的提问，我正在为您分析..."
}