package bazi

import (
	"time"
)

// 天干地支常量
var (
	Tiangan = []string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"}
	Dizhi   = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}
)

// 五行属性映射
var WuxingMap = map[string]string{
	// 天干五行
	"甲": "木", "乙": "木", "丙": "火", "丁": "火", "戊": "土",
	"己": "土", "庚": "金", "辛": "金", "壬": "水", "癸": "水",
	// 地支五行
	"子": "水", "丑": "土", "寅": "木", "卯": "木", "辰": "土",
	"巳": "火", "午": "火", "未": "土", "申": "金", "酉": "金",
	"戌": "土", "亥": "水",
}

// Pillar 柱结构
type Pillar struct {
	Tiangan string `json:"tiangan"` // 天干
	Dizhi   string `json:"dizhi"`   // 地支
	Wuxing  string `json:"wuxing"`  // 五行
}

// Bazi 八字结构
type Bazi struct {
	Year  Pillar `json:"year"`  // 年柱
	Month Pillar `json:"month"` // 月柱
	Day   Pillar `json:"day"`   // 日柱
	Hour  Pillar `json:"hour"`  // 时柱
}

// WuxingCount 五行统计
type WuxingCount struct {
	Wood  int `json:"wood"`  // 木
	Fire  int `json:"fire"`  // 火
	Earth int `json:"earth"` // 土
	Metal int `json:"metal"` // 金
	Water int `json:"water"` // 水
}

// BaziAnalysis 八字分析结果
type BaziAnalysis struct {
	Bazi          Bazi        `json:"bazi"`
	WuxingCount   WuxingCount `json:"wuxing_count"`
	DayMaster     string      `json:"day_master"`     // 日主
	IsStrong      bool        `json:"is_strong"`      // 身强身弱
	MissingWuxing []string    `json:"missing_wuxing"` // 缺失五行
}

// Calculator 八字计算器
type Calculator struct{}

// NewCalculator 创建新的计算器
func NewCalculator() *Calculator {
	return &Calculator{}
}

// Calculate 根据出生时间计算八字
func (c *Calculator) Calculate(birthTime time.Time) (*BaziAnalysis, error) {
	year := birthTime.Year()
	month := int(birthTime.Month())
	day := birthTime.Day()
	hour := birthTime.Hour()

	// 计算各柱
	yearPillar := c.calculateYearPillar(year)
	monthPillar := c.calculateMonthPillar(year, month)
	dayPillar := c.calculateDayPillar(year, month, day)
	hourPillar := c.calculateHourPillar(dayPillar.Tiangan, hour)

	bazi := Bazi{
		Year:  yearPillar,
		Month: monthPillar,
		Day:   dayPillar,
		Hour:  hourPillar,
	}

	// 分析五行
	wuxingCount := c.analyzeWuxing(bazi)
	missingWuxing := c.findMissingWuxing(wuxingCount)

	analysis := &BaziAnalysis{
		Bazi:          bazi,
		WuxingCount:   wuxingCount,
		DayMaster:     dayPillar.Tiangan,
		IsStrong:      c.analyzeDayMasterStrength(bazi),
		MissingWuxing: missingWuxing,
	}

	return analysis, nil
}

// calculateYearPillar 计算年柱
func (c *Calculator) calculateYearPillar(year int) Pillar {
	// 以1984年甲子年为基准
	baseYear := 1984
	offset := (year - baseYear) % 60
	if offset < 0 {
		offset += 60
	}

	tianganIndex := offset % 10
	dizhiIndex := offset % 12

	tiangan := Tiangan[tianganIndex]
	dizhi := Dizhi[dizhiIndex]

	return Pillar{
		Tiangan: tiangan,
		Dizhi:   dizhi,
		Wuxing:  WuxingMap[tiangan] + WuxingMap[dizhi],
	}
}

// calculateMonthPillar 计算月柱
func (c *Calculator) calculateMonthPillar(year, month int) Pillar {
	yearPillar := c.calculateYearPillar(year)
	yearTianganIndex := c.getTianganIndex(yearPillar.Tiangan)

	// 年干起月法
	monthTianganStart := map[int]int{
		0: 2, 1: 4, 2: 6, 3: 8, 4: 0, // 甲己年
		5: 2, 6: 4, 7: 6, 8: 8, 9: 0, // 乙庚年等
	}[yearTianganIndex%5] + (yearTianganIndex/5)*2

	monthTianganIndex := (monthTianganStart + month - 1) % 10
	monthDizhiIndex := (month + 1) % 12

	tiangan := Tiangan[monthTianganIndex]
	dizhi := Dizhi[monthDizhiIndex]

	return Pillar{
		Tiangan: tiangan,
		Dizhi:   dizhi,
		Wuxing:  WuxingMap[tiangan] + WuxingMap[dizhi],
	}
}

// calculateDayPillar 计算日柱
func (c *Calculator) calculateDayPillar(year, month, day int) Pillar {
	// 使用简化的日柱计算方法
	// 这里需要复杂的万年历计算，简化处理
	baseDate := time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
	targetDate := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)

	days := int(targetDate.Sub(baseDate).Hours() / 24)
	// 1900年1月1日为甲戌日，序号为10
	dayOffset := (days + 10) % 60

	tianganIndex := dayOffset % 10
	dizhiIndex := dayOffset % 12

	tiangan := Tiangan[tianganIndex]
	dizhi := Dizhi[dizhiIndex]

	return Pillar{
		Tiangan: tiangan,
		Dizhi:   dizhi,
		Wuxing:  WuxingMap[tiangan] + WuxingMap[dizhi],
	}
}

// calculateHourPillar 计算时柱
func (c *Calculator) calculateHourPillar(dayTiangan string, hour int) Pillar {
	dayTianganIndex := c.getTianganIndex(dayTiangan)

	// 时辰地支对应
	hourDizhiIndex := (hour + 1) / 2 % 12

	// 日干起时法
	hourTianganStart := []int{0, 2, 4, 6, 8, 0, 2, 4, 6, 8}[dayTianganIndex]
	hourTianganIndex := (hourTianganStart + hourDizhiIndex) % 10

	tiangan := Tiangan[hourTianganIndex]
	dizhi := Dizhi[hourDizhiIndex]

	return Pillar{
		Tiangan: tiangan,
		Dizhi:   dizhi,
		Wuxing:  WuxingMap[tiangan] + WuxingMap[dizhi],
	}
}

// analyzeWuxing 分析五行
func (c *Calculator) analyzeWuxing(bazi Bazi) WuxingCount {
	count := WuxingCount{}
	pillars := []Pillar{bazi.Year, bazi.Month, bazi.Day, bazi.Hour}

	for _, pillar := range pillars {
		// 统计天干五行
		switch WuxingMap[pillar.Tiangan] {
		case "木":
			count.Wood++
		case "火":
			count.Fire++
		case "土":
			count.Earth++
		case "金":
			count.Metal++
		case "水":
			count.Water++
		}

		// 统计地支五行
		switch WuxingMap[pillar.Dizhi] {
		case "木":
			count.Wood++
		case "火":
			count.Fire++
		case "土":
			count.Earth++
		case "金":
			count.Metal++
		case "水":
			count.Water++
		}
	}

	return count
}

// findMissingWuxing 查找缺失的五行
func (c *Calculator) findMissingWuxing(count WuxingCount) []string {
	var missing []string

	if count.Wood == 0 {
		missing = append(missing, "木")
	}
	if count.Fire == 0 {
		missing = append(missing, "火")
	}
	if count.Earth == 0 {
		missing = append(missing, "土")
	}
	if count.Metal == 0 {
		missing = append(missing, "金")
	}
	if count.Water == 0 {
		missing = append(missing, "水")
	}

	return missing
}

// analyzeDayMasterStrength 分析日主强弱
func (c *Calculator) analyzeDayMasterStrength(bazi Bazi) bool {
	// 简化的身强身弱判断
	dayMasterWuxing := WuxingMap[bazi.Day.Tiangan]
	supportCount := 0

	// 检查其他柱是否支持日主
	pillars := []Pillar{bazi.Year, bazi.Month, bazi.Hour}
	for _, pillar := range pillars {
		if WuxingMap[pillar.Tiangan] == dayMasterWuxing || WuxingMap[pillar.Dizhi] == dayMasterWuxing {
			supportCount++
		}
		// 检查生扶关系（简化）
		if c.isSupporting(dayMasterWuxing, WuxingMap[pillar.Tiangan]) ||
			c.isSupporting(dayMasterWuxing, WuxingMap[pillar.Dizhi]) {
			supportCount++
		}
	}

	return supportCount >= 2
}

// isSupporting 判断是否为生扶关系
func (c *Calculator) isSupporting(target, source string) bool {
	supportMap := map[string]string{
		"木": "水", // 水生木
		"火": "木", // 木生火
		"土": "火", // 火生土
		"金": "土", // 土生金
		"水": "金", // 金生水
	}

	return supportMap[target] == source
}

// getTianganIndex 获取天干索引
func (c *Calculator) getTianganIndex(tiangan string) int {
	for i, tg := range Tiangan {
		if tg == tiangan {
			return i
		}
	}
	return 0
}

// GetBaziString 获取八字字符串表示
func (analysis *BaziAnalysis) GetBaziString() string {
	return analysis.Bazi.Year.Tiangan + analysis.Bazi.Year.Dizhi + " " +
		analysis.Bazi.Month.Tiangan + analysis.Bazi.Month.Dizhi + " " +
		analysis.Bazi.Day.Tiangan + analysis.Bazi.Day.Dizhi + " " +
		analysis.Bazi.Hour.Tiangan + analysis.Bazi.Hour.Dizhi
}
