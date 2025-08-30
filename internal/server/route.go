package server

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/q1mi/gin-advanced-layout/internal/handler/calc"
	"github.com/q1mi/gin-advanced-layout/pkg/logging"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// NewServer 创建HTTP服务器
func NewServer(cfg *viper.Viper, calcHandler *calc.Handler, logger *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(logging.GinLogger(), logging.GinRecovery(true)) // 日志中间件，记录请求日志
	
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	
	corsCfg := cors.DefaultConfig()
	corsCfg.AllowHeaders = append(corsCfg.AllowHeaders, "Authorization")
	corsCfg.AllowAllOrigins = true
	r.Use(cors.New(corsCfg)) // CORS 跨域中间件，简单粗暴，直接放行所有跨域请求
	
	// API路由组
	apiV1 := r.Group("/api/v1")
	{
		// 计算相关路由
		apiV1.GET("/add", calcHandler.Add)
	}

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"msg": "404",
		})
	})
	
	logger.Info("HTTP server routes configured")
	return r
}

