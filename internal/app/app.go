package app

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/q1mi/gin-advanced-layout/internal/biz/calc"
	authHandler "github.com/q1mi/gin-advanced-layout/internal/handler/auth"
	calcHandler "github.com/q1mi/gin-advanced-layout/internal/handler/calc"
	"github.com/q1mi/gin-advanced-layout/internal/data"
	calcRepo "github.com/q1mi/gin-advanced-layout/internal/data/calc"
	"github.com/q1mi/gin-advanced-layout/internal/server"
	"github.com/q1mi/gin-advanced-layout/pkg/jwt"
	"github.com/q1mi/gin-advanced-layout/pkg/logging"
	"github.com/q1mi/gin-advanced-layout/pkg/snowflake"
)

// NewDB 创建数据库连接
func NewDB(cfg *viper.Viper) *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.GetString("mysql.user"),
		cfg.GetString("mysql.password"),
		cfg.GetString("mysql.host"),
		cfg.GetString("mysql.port"),
		cfg.GetString("mysql.dbname"),
	)
	db, err := gorm.Open(mysql.Open(dsn))
	if err != nil {
		panic(fmt.Errorf("connect db fail: %w", err))
	}
	sqlDB, err := db.DB()
	if err != nil {
		panic(fmt.Errorf("connect db fail: %w", err))
	}
	// 设置连接池参数
	sqlDB.SetMaxIdleConns(cfg.GetInt("mysql.max_idle_conns"))
	sqlDB.SetMaxOpenConns(cfg.GetInt("mysql.max_open_conns"))
	sqlDB.SetConnMaxLifetime(cfg.GetDuration("mysql.max_lifetime"))
	return db
}

// NewRedis 创建Redis连接
func NewRedis(cfg *viper.Viper) *redis.Client {
	addr := fmt.Sprintf("%s:%d", cfg.GetString("redis.host"), cfg.GetInt("redis.port"))
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.GetString("redis.password"),
		DB:       cfg.GetInt("redis.db"),
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic(fmt.Errorf("init redis failed, err:%w", err))
	}
	return rdb
}

// NewLogger 创建日志实例
func NewLogger(cfg *viper.Viper) (*zap.Logger, error) {
	logger, err := logging.NewLogger(cfg)
	if err != nil {
		return nil, fmt.Errorf("init logger failed, err:%w", err)
	}
	return logger, nil
}

// NewData 创建数据层实例
func NewData(db *gorm.DB, redis *redis.Client, logger *zap.Logger) *data.Data {
	return data.NewData(db, redis, logger)
}

// NewCalcRepository 创建计算数据访问层
func NewCalcRepository(data *data.Data) calcRepo.Repository {
	return calcRepo.NewRepository(data)
}

// NewCalcService 创建计算业务逻辑层
func NewCalcService(calcRepo calcRepo.Repository, logger *zap.Logger) calc.Service {
	return calc.NewService(calcRepo, logger)
}

// NewCalcHandler 创建计算处理器
func NewCalcHandler(calcService calc.Service, logger *zap.Logger) *calcHandler.Handler {
	return calcHandler.NewHandler(calcService, logger)
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(jwtService *jwt.JWT, logger *zap.Logger) *authHandler.Handler {
	return authHandler.NewHandler(jwtService, logger)
}

// NewJWT 创建JWT实例
func NewJWT(cfg *viper.Viper) *jwt.JWT {
	return jwt.NewJWT(cfg)
}

// NewSnowflake 创建Snowflake实例
func NewSnowflake(cfg *viper.Viper) (*snowflake.Snowflake, error) {
	return snowflake.NewSnowflake(cfg)
}

// NewHTTPServer 创建HTTP服务器
func NewHTTPServer(cfg *viper.Viper, calcHandler *calcHandler.Handler, authHandler *authHandler.Handler, jwtService *jwt.JWT, logger *zap.Logger) *gin.Engine {
	return server.NewServer(cfg, calcHandler, authHandler, jwtService, logger)
}