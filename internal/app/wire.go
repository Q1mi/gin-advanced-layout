//go:build wireinject

package app

import (
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/spf13/viper"
)

// ProviderSet 定义所有的Provider
var ProviderSet = wire.NewSet(
	// 基础设施层
	NewDB,
	NewRedis,
	NewLogger,
	NewJWT,
	NewSnowflake,
	
	// 数据层
	NewData,
	NewCalcRepository,
	
	// 业务逻辑层
	NewCalcService,
	
	// 处理器层
	NewCalcHandler,
	NewAuthHandler,
	
	// 服务器层
	NewHTTPServer,
)

// NewApp 创建应用实例
func NewApp(cfg *viper.Viper) (*gin.Engine, func(), error) {
	panic(wire.Build(ProviderSet))
}