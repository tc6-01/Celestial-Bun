package db

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"celestial-bun/internal/models"
)

// Database 数据库连接
type Database struct {
	DB *gorm.DB
}

// NewDatabase 创建数据库连接
func NewDatabase(dbPath string) (*Database, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	database := &Database{DB: db}

	// 自动迁移
	if err := database.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return database, nil
}

// AutoMigrate 自动迁移数据库表
func (d *Database) AutoMigrate() error {
	return d.DB.AutoMigrate(
		&models.User{},
		&models.BaziRecord{},
		&models.FortuneReport{},
		&models.ChatSession{},
		&models.ChatMessage{},
		&models.APIUsage{},
	)
}

// CreateUser 创建用户
func (d *Database) CreateUser(user *models.User) error {
	return d.DB.Create(user).Error
}

// GetUserByID 根据ID获取用户
func (d *Database) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := d.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateBaziRecord 创建八字记录
func (d *Database) CreateBaziRecord(record *models.BaziRecord) error {
	return d.DB.Create(record).Error
}

// GetBaziRecordByUserID 根据用户ID获取八字记录
func (d *Database) GetBaziRecordByUserID(userID uint) (*models.BaziRecord, error) {
	var record models.BaziRecord
	err := d.DB.Where("user_id = ?", userID).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// CreateFortuneReport 创建算命报告
func (d *Database) CreateFortuneReport(report *models.FortuneReport) error {
	return d.DB.Create(report).Error
}

// GetFortuneReportByBaziID 根据八字记录ID获取算命报告
func (d *Database) GetFortuneReportByBaziID(baziID uint) (*models.FortuneReport, error) {
	var report models.FortuneReport
	err := d.DB.Where("bazi_record_id = ?", baziID).First(&report).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

// CreateChatSession 创建聊天会话
func (d *Database) CreateChatSession(session *models.ChatSession) error {
	return d.DB.Create(session).Error
}

// GetChatSessionByID 根据ID获取聊天会话
func (d *Database) GetChatSessionByID(id uint) (*models.ChatSession, error) {
	var session models.ChatSession
	err := d.DB.Preload("Messages").First(&session, id).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// CreateChatMessage 创建聊天消息
func (d *Database) CreateChatMessage(message *models.ChatMessage) error {
	return d.DB.Create(message).Error
}

// GetChatMessagesBySessionID 根据会话ID获取聊天消息
func (d *Database) GetChatMessagesBySessionID(sessionID uint) ([]models.ChatMessage, error) {
	var messages []models.ChatMessage
	err := d.DB.Where("session_id = ?", sessionID).Order("created_at asc").Find(&messages).Error
	return messages, err
}

// CreateAPIUsage 创建API使用记录
func (d *Database) CreateAPIUsage(usage *models.APIUsage) error {
	return d.DB.Create(usage).Error
}

// GetAPIUsageByUserID 根据用户ID获取API使用记录
func (d *Database) GetAPIUsageByUserID(userID uint) ([]models.APIUsage, error) {
	var usage []models.APIUsage
	err := d.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&usage).Error
	return usage, err
}
