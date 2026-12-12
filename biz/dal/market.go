package dal

import (
	"context"

	"gorm.io/gorm"
)

type HotTopicRecord struct {
	ID     uint   `gorm:"primaryKey"`
	Date   string `gorm:"column:date;uniqueIndex"`
	Topics string `gorm:"column:topics;type:text"`
}

func (h *HotTopicRecord) TableName() string {
	return "hot_topic"
}

// GetHotTopicByDate 按日期获取热点数据
func GetHotTopicByDate(ctx context.Context, date string) (*HotTopicRecord, error) {
	var record HotTopicRecord
	result := db.WithContext(ctx).Where("date = ?", date).First(&record)
	if result.Error == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &record, result.Error
}

// GetLatestHotTopic 获取最新一条热点数据
func GetLatestHotTopic(ctx context.Context) (*HotTopicRecord, error) {
	var record HotTopicRecord
	result := db.WithContext(ctx).Order("date DESC").First(&record)
	if result.Error == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &record, result.Error
}

// UpsertHotTopic 创建或更新热点数据
func UpsertHotTopic(ctx context.Context, record *HotTopicRecord) error {
	var existing HotTopicRecord
	result := db.WithContext(ctx).Where("date = ?", record.Date).First(&existing)
	if result.Error == gorm.ErrRecordNotFound {
		return db.WithContext(ctx).Create(record).Error
	}
	existing.Topics = record.Topics
	return db.WithContext(ctx).Save(&existing).Error
}
