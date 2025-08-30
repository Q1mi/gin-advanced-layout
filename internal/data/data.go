package data

import (
	"context"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Data 数据层结构体，封装所有数据库连接
type Data struct {
	db     *gorm.DB
	redis  *redis.Client
	logger *zap.Logger
}

// NewData 创建数据层实例
func NewData(db *gorm.DB, redis *redis.Client, logger *zap.Logger) *Data {
	return &Data{
		db:     db,
		redis:  redis,
		logger: logger,
	}
}

// DB 获取数据库连接
func (d *Data) DB(ctx context.Context) *gorm.DB {
	return d.db.WithContext(ctx)
}

// Redis 获取Redis连接
func (d *Data) Redis() *redis.Client {
	return d.redis
}

// Logger 获取日志实例
func (d *Data) Logger() *zap.Logger {
	return d.logger
}