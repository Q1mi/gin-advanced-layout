package server

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/q1mi/gin-advanced-layout/internal/handler/auth"
	"github.com/q1mi/gin-advanced-layout/internal/handler/calc"
	"github.com/q1mi/gin-advanced-layout/internal/middleware"
	"github.com/q1mi/gin-advanced-layout/pkg/jwt"
	"github.com/q1mi/gin-advanced-layout/pkg/logging"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// NewServer 创建HTTP服务器
func NewServer(cfg *viper.Viper, calcHandler *calc.Handler, authHandler *auth.Handler, jwtService *jwt.JWT, logger *zap.Logger) *gin.Engine {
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
	
	// 公开API路由组 - 不需要认证
	publicAPI := r.Group("/api/v1")
	{
		// 认证相关路由
		publicAPI.POST("/login", authHandler.Login)
		
		// 不需要认证的路由
		publicAPI.GET("/add", calcHandler.Add)
	}
	
	// 受保护的API路由组 - 需要JWT认证
	protectedAPI := r.Group("/api/v1/protected")
	protectedAPI.Use(middleware.Auth(jwtService, logger)) // 使用JWT认证中间件
	{
		// 需要认证的路由示例
		protectedAPI.GET("/profile", func(c *gin.Context) {
			// 从中间件设置的上下文中获取用户ID
			userID, exists := c.Get(middleware.CtxKeyUserID)
			if !exists {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"message": "protected endpoint",
				"user_id": userID,
			})
		})
		
		// 可以添加更多需要认证的路由
		// protectedAPI.POST("/data", handler.CreateData)
		// protectedAPI.PUT("/data/:id", handler.UpdateData)
		// protectedAPI.DELETE("/data/:id", handler.DeleteData)
	}

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"msg": "404",
		})
	})
	
	logger.Info("HTTP server routes configured")
	return r
}

