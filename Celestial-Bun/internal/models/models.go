package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户表
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	Name      string         `gorm:"size:100;not null" json:"name"`
	Gender    string         `gorm:"size:10" json:"gender"`
	BirthTime time.Time      `gorm:"not null" json:"birth_time"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	BaziRecords  []BaziRecord  `gorm:"foreignKey:UserID" json:"bazi_records,omitempty"`
	ChatSessions []ChatSession `gorm:"foreignKey:UserID" json:"chat_sessions,omitempty"`
}

// BaziRecord 八字记录表
type BaziRecord struct {
	ID     uint `gorm:"primarykey" json:"id"`
	UserID uint `gorm:"not null;index" json:"user_id"`

	// 八字信息
	YearTiangan  string `gorm:"size:10;not null" json:"year_tiangan"`
	YearDizhi    string `gorm:"size:10;not null" json:"year_dizhi"`
	MonthTiangan string `gorm:"size:10;not null" json:"month_tiangan"`
	MonthDizhi   string `gorm:"size:10;not null" json:"month_dizhi"`
	DayTiangan   string `gorm:"size:10;not null" json:"day_tiangan"`
	DayDizhi     string `gorm:"size:10;not null" json:"day_dizhi"`
	HourTiangan  string `gorm:"size:10;not null" json:"hour_tiangan"`
	HourDizhi    string `gorm:"size:10;not null" json:"hour_dizhi"`

	// 五行统计
	WoodCount  int `gorm:"default:0" json:"wood_count"`
	FireCount  int `gorm:"default:0" json:"fire_count"`
	EarthCount int `gorm:"default:0" json:"earth_count"`
	MetalCount int `gorm:"default:0" json:"metal_count"`
	WaterCount int `gorm:"default:0" json:"water_count"`

	// 分析结果
	DayMaster     string `gorm:"size:10;not null" json:"day_master"`
	IsStrong      bool   `gorm:"default:false" json:"is_strong"`
	MissingWuxing string `gorm:"size:100" json:"missing_wuxing"` // JSON字符串存储缺失五行

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	User           User            `gorm:"foreignKey:UserID" json:"user,omitempty"`
	FortuneReports []FortuneReport `gorm:"foreignKey:BaziRecordID" json:"fortune_reports,omitempty"`
	ChatSessions   []ChatSession   `gorm:"foreignKey:BaziRecordID" json:"chat_sessions,omitempty"`
}

// FortuneReport 算命报告表
type FortuneReport struct {
	ID           uint `gorm:"primarykey" json:"id"`
	BaziRecordID uint `gorm:"not null;index" json:"bazi_record_id"`

	// 报告内容
	Summary      string `gorm:"type:text" json:"summary"`
	Personality  string `gorm:"type:text" json:"personality"` // JSON字符串存储性格特点数组
	Career       string `gorm:"type:text" json:"career"`
	Wealth       string `gorm:"type:text" json:"wealth"`
	Relationship string `gorm:"type:text" json:"relationship"`
	Health       string `gorm:"type:text" json:"health"`
	Lucky        string `gorm:"type:text" json:"lucky"` // JSON字符串存储幸运信息
	Advice       string `gorm:"type:text" json:"advice"`

	// 原始AI响应
	RawResponse string `gorm:"type:text" json:"raw_response"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	BaziRecord BaziRecord `gorm:"foreignKey:BaziRecordID" json:"bazi_record,omitempty"`
}

// ChatSession 聊天会话表
type ChatSession struct {
	ID           uint   `gorm:"primarykey" json:"id"`
	UserID       uint   `gorm:"not null;index" json:"user_id"`
	BaziRecordID uint   `gorm:"not null;index" json:"bazi_record_id"`
	SessionName  string `gorm:"size:200" json:"session_name"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	User       User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	BaziRecord BaziRecord    `gorm:"foreignKey:BaziRecordID" json:"bazi_record,omitempty"`
	Messages   []ChatMessage `gorm:"foreignKey:SessionID" json:"messages,omitempty"`
}

// ChatMessage 聊天消息表
type ChatMessage struct {
	ID        uint `gorm:"primarykey" json:"id"`
	SessionID uint `gorm:"not null;index" json:"session_id"`

	Role    string `gorm:"size:20;not null" json:"role"` // user, assistant
	Content string `gorm:"type:text;not null" json:"content"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Session ChatSession `gorm:"foreignKey:SessionID" json:"session,omitempty"`
}

// APIUsage API使用记录表
type APIUsage struct {
	ID     uint `gorm:"primarykey" json:"id"`
	UserID uint `gorm:"index" json:"user_id"`

	APIType    string  `gorm:"size:50;not null" json:"api_type"` // fortune, chat
	Model      string  `gorm:"size:50" json:"model"`
	TokensUsed int     `gorm:"default:0" json:"tokens_used"`
	Cost       float64 `gorm:"type:decimal(10,4);default:0" json:"cost"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 自定义表名
func (User) TableName() string {
	return "users"
}

func (BaziRecord) TableName() string {
	return "bazi_records"
}

func (FortuneReport) TableName() string {
	return "fortune_reports"
}

func (ChatSession) TableName() string {
	return "chat_sessions"
}

func (ChatMessage) TableName() string {
	return "chat_messages"
}

func (APIUsage) TableName() string {
	return "api_usage"
}

// GetBaziString 获取八字字符串
func (br *BaziRecord) GetBaziString() string {
	return br.YearTiangan + br.YearDizhi + " " +
		br.MonthTiangan + br.MonthDizhi + " " +
		br.DayTiangan + br.DayDizhi + " " +
		br.HourTiangan + br.HourDizhi
}
