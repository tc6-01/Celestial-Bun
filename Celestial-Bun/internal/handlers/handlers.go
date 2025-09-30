package handlers

import (
	"net/http"
	"strconv"
	"time"

	"celestial-bun/internal/ai"
	"celestial-bun/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/gotomicro/ego/core/elog"
	"github.com/gotomicro/ego/server/egin"
)

// Handler HTTP处理器
type Handler struct {
	services *services.Services
}

// NewHandler 创建处理器
func NewHandler(svc *services.Services) *Handler {
	return &Handler{
		services: svc,
	}
}

// SetupRoutes 设置路由
func SetupRoutes(server *egin.Component, svc *services.Services) {
	h := NewHandler(svc)

	// 健康检查
	server.GET("/health", h.HealthCheck)

	// 主页
	server.GET("/", h.HomePage)

	// 前端页面
	server.GET("/app", h.AppPage)

	// API路由组
	api := server.Group("/api/v1")
	{
		// 八字计算
		api.POST("/calculate", h.CalculateBazi)

		// AI算命
		api.POST("/fortune", h.GenerateFortune)

		// 聊天对话
		api.POST("/chat", h.ChatResponse)

		// 用户管理
		users := api.Group("/users")
		{
			users.POST("", h.CreateUser)
			users.GET("/:id", h.GetUser)
			users.GET("/:id/bazi", h.GetUserBazi)
			users.GET("/:id/fortune", h.GetUserFortune)
		}

		// 八字记录
		bazi := api.Group("/bazi")
		{
			bazi.GET("/:id", h.GetBaziRecord)
		}
	}

	// 静态文件
	server.Static("/static", "./web/static")
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"service":   "celestial-bun",
		"version":   h.services.Config.App.Version,
		"timestamp": time.Now().Unix(),
	})
}

// HomePage 主页
func (h *Handler) HomePage(c *gin.Context) {
	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>赛博算命系统 - Ego版本</title>
    <style>
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; 
            max-width: 900px; 
            margin: 0 auto; 
            padding: 20px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            min-height: 100vh;
        }
        .header { text-align: center; margin-bottom: 40px; }
        .header h1 { font-size: 3em; margin-bottom: 10px; text-shadow: 2px 2px 4px rgba(0,0,0,0.5); }
        .subtitle { font-size: 1.2em; opacity: 0.9; }
        .features { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 20px; margin: 40px 0; }
        .feature { background: rgba(255,255,255,0.1); padding: 20px; border-radius: 10px; backdrop-filter: blur(10px); }
        .api-section { background: rgba(255,255,255,0.1); padding: 30px; border-radius: 15px; margin: 20px 0; }
        .endpoint { margin: 15px 0; padding: 15px; background: rgba(255,255,255,0.05); border-radius: 8px; }
        .method { font-weight: bold; color: #4CAF50; font-family: monospace; }
        .path { font-family: monospace; color: #81C784; }
        .description { margin-top: 8px; opacity: 0.9; }
        .footer { text-align: center; margin-top: 50px; opacity: 0.8; }
        .tech-stack { display: flex; justify-content: center; gap: 15px; margin: 20px 0; flex-wrap: wrap; }
        .tech-item { background: rgba(255,255,255,0.2); padding: 8px 15px; border-radius: 20px; font-size: 0.9em; }
    </style>
</head>
<body>
    <div class="header">
        <h1>🔮 赛博算命系统</h1>
        <p class="subtitle">基于 Ego 微服务框架的AI算命平台</p>
        <div class="tech-stack">
            <span class="tech-item">Go + Ego Framework</span>
            <span class="tech-item">GORM + SQLite</span>
            <span class="tech-item">OpenAI GPT-4</span>
            <span class="tech-item">Prometheus监控</span>
        </div>
    </div>
    
    <div class="features">
        <div class="feature">
            <h3>🎯 精准八字计算</h3>
            <p>基于传统天干地支系统，支持任意日期时间的八字计算，五行分析和身强身弱判断。</p>
        </div>
        <div class="feature">
            <h3>🤖 AI智能分析</h3>
            <p>集成OpenAI GPT-4，提供专业的命理分析，包括性格、事业、财运、感情等全方位解读。</p>
        </div>
        <div class="feature">
            <h3>💬 智能问答</h3>
            <p>支持连续对话的命理咨询，基于八字信息提供个性化建议和开运方法。</p>
        </div>
        <div class="feature">
            <h3>📊 企业级特性</h3>
            <p>基于Ego框架，提供监控、链路追踪、限流熔断等企业级功能。</p>
        </div>
    </div>
    
    <div class="api-section">
        <h3>📡 API 接口文档</h3>
        <div class="endpoint">
            <div><span class="method">GET</span> <span class="path">/health</span></div>
            <div class="description">健康检查接口</div>
        </div>
        <div class="endpoint">
            <div><span class="method">POST</span> <span class="path">/api/v1/calculate</span></div>
            <div class="description">八字计算接口，输入出生时间返回八字分析</div>
        </div>
        <div class="endpoint">
            <div><span class="method">POST</span> <span class="path">/api/v1/fortune</span></div>
            <div class="description">AI算命分析接口，生成详细的命理报告</div>
        </div>
        <div class="endpoint">
            <div><span class="method">POST</span> <span class="path">/api/v1/chat</span></div>
            <div class="description">智能问答接口，支持基于八字的对话咨询</div>
        </div>
        <div class="endpoint">
            <div><span class="method">GET</span> <span class="path">/metrics</span></div>
            <div class="description">Prometheus监控指标</div>
        </div>
    </div>
    
    <div class="footer">
        <p>🌟 Celestial-Bun v` + h.services.Config.App.Version + ` | Powered by Ego Framework</p>
        <p>访问 <a href="/health" style="color: #81C784;">/health</a> 检查服务状态 | 
           访问 <a href="/metrics" style="color: #81C784;">/metrics</a> 查看监控指标</p>
    </div>
</body>
</html>`

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html)
}

// CalculateRequest 八字计算请求
type CalculateRequest struct {
	BirthTime string `json:"birth_time" binding:"required"` // 格式: "2006-01-02 15:04"
	Name      string `json:"name,omitempty"`
	Gender    string `json:"gender,omitempty"`
}

// CalculateBazi 计算八字
func (h *Handler) CalculateBazi(c *gin.Context) {
	var req CalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析时间
	birthTime, err := time.Parse("2006-01-02 15:04", req.BirthTime)
	if err != nil {
		// 尝试其他格式
		if birthTime, err = time.Parse("2006-01-02", req.BirthTime); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "时间格式错误，请使用 YYYY-MM-DD HH:MM 或 YYYY-MM-DD"})
			return
		}
		// 如果只有日期，设置为中午12点
		birthTime = birthTime.Add(12 * time.Hour)
	}

	// 计算八字
	analysis, err := h.services.Calculator.Calculate(birthTime)
	if err != nil {
		elog.Error("calculate bazi failed", elog.FieldErr(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "八字计算失败"})
		return
	}

	// 记录日志
	elog.Info("bazi calculated",
		elog.String("birth_time", req.BirthTime),
		elog.String("bazi", analysis.GetBaziString()),
		elog.String("day_master", analysis.DayMaster))

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    analysis,
	})
}

// FortuneRequest AI算命请求
type FortuneRequest struct {
	BirthTime string `json:"birth_time" binding:"required"`
	Name      string `json:"name,omitempty"`
	Gender    string `json:"gender,omitempty"`
}

// GenerateFortune 生成算命报告
func (h *Handler) GenerateFortune(c *gin.Context) {
	var req FortuneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查AI客户端
	if h.services.AIClient == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI服务未配置"})
		return
	}

	// 解析时间并计算八字
	birthTime, err := time.Parse("2006-01-02 15:04", req.BirthTime)
	if err != nil {
		if birthTime, err = time.Parse("2006-01-02", req.BirthTime); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "时间格式错误"})
			return
		}
		birthTime = birthTime.Add(12 * time.Hour)
	}

	analysis, err := h.services.Calculator.Calculate(birthTime)
	if err != nil {
		elog.Error("calculate bazi failed", elog.FieldErr(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "八字计算失败"})
		return
	}

	// 构建AI请求
	userInfo := ai.UserInfo{
		Name:      req.Name,
		Gender:    req.Gender,
		BirthTime: birthTime.Format("2006年01月02日 15:04"),
	}

	aiReq := &ai.FortuneRequest{
		Analysis: analysis,
		UserInfo: userInfo,
	}

	// 调用AI生成报告
	ctx := c.Request.Context()
	response, err := h.services.AIClient.GenerateFortune(ctx, aiReq)
	if err != nil {
		elog.Error("generate fortune failed", elog.FieldErr(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI分析失败"})
		return
	}

	// 记录日志
	elog.Info("fortune generated",
		elog.String("birth_time", req.BirthTime),
		elog.String("name", req.Name),
		elog.String("bazi", analysis.GetBaziString()))

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"bazi_analysis":  analysis,
			"fortune_report": response,
		},
	})
}

// ChatRequest 聊天请求
type ChatRequest struct {
	BirthTime string `json:"birth_time" binding:"required"`
	Question  string `json:"question" binding:"required"`
	Name      string `json:"name,omitempty"`
	Gender    string `json:"gender,omitempty"`
	Context   string `json:"context,omitempty"`
}

// ChatResponse 聊天回复
func (h *Handler) ChatResponse(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查AI客户端
	if h.services.AIClient == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI服务未配置"})
		return
	}

	// 解析时间并计算八字
	birthTime, err := time.Parse("2006-01-02 15:04", req.BirthTime)
	if err != nil {
		if birthTime, err = time.Parse("2006-01-02", req.BirthTime); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "时间格式错误"})
			return
		}
		birthTime = birthTime.Add(12 * time.Hour)
	}

	analysis, err := h.services.Calculator.Calculate(birthTime)
	if err != nil {
		elog.Error("calculate bazi failed", elog.FieldErr(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "八字计算失败"})
		return
	}

	// 构建聊天请求
	userInfo := ai.UserInfo{
		Name:      req.Name,
		Gender:    req.Gender,
		BirthTime: birthTime.Format("2006年01月02日 15:04"),
	}

	aiReq := &ai.FortuneRequest{
		Analysis: analysis,
		UserInfo: userInfo,
		Question: req.Question,
		Context:  req.Context,
	}

	// 调用AI聊天
	ctx := c.Request.Context()
	response, err := h.services.AIClient.ChatResponse(ctx, aiReq)
	if err != nil {
		elog.Error("chat response failed", elog.FieldErr(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI回复失败"})
		return
	}

	// 记录日志
	elog.Info("chat response generated",
		elog.String("question", req.Question),
		elog.String("bazi", analysis.GetBaziString()))

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"question": req.Question,
			"response": response,
			"bazi":     analysis.GetBaziString(),
		},
	})
}

// CreateUser 创建用户
func (h *Handler) CreateUser(c *gin.Context) {
	var req struct {
		Name      string `json:"name" binding:"required"`
		Gender    string `json:"gender"`
		BirthTime string `json:"birth_time" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	birthTime, err := time.Parse("2006-01-02 15:04", req.BirthTime)
	if err != nil {
		if birthTime, err = time.Parse("2006-01-02", req.BirthTime); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "时间格式错误"})
			return
		}
		birthTime = birthTime.Add(12 * time.Hour)
	}

	user := &models.User{
		Name:      req.Name,
		Gender:    req.Gender,
		BirthTime: birthTime,
	}

	if err := h.services.DB.Create(user).Error; err != nil {
		elog.Error("create user failed", elog.FieldErr(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    0,
		"message": "success",
		"data":    user,
	})
}

// GetUser 获取用户信息
func (h *Handler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	var user models.User
	if err := h.services.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    user,
	})
}

// GetUserBazi 获取用户八字
func (h *Handler) GetUserBazi(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	var user models.User
	if err := h.services.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 计算八字
	analysis, err := h.services.Calculator.Calculate(user.BirthTime)
	if err != nil {
		elog.Error("calculate user bazi failed", elog.FieldErr(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "八字计算失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"user":          user,
			"bazi_analysis": analysis,
		},
	})
}

// GetUserFortune 获取用户算命报告
func (h *Handler) GetUserFortune(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	var user models.User
	if err := h.services.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 查找算命报告
	var reports []models.FortuneReport
	if err := h.services.DB.Where("user_id = ?", id).Order("created_at desc").Find(&reports).Error; err != nil {
		elog.Error("get user fortune failed", elog.FieldErr(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询报告失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"user":    user,
			"reports": reports,
		},
	})
}

// GetBaziRecord 获取八字记录
func (h *Handler) GetBaziRecord(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的记录ID"})
		return
	}

	var record models.BaziRecord
	if err := h.services.DB.Preload("User").First(&record, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    record,
	})
}
