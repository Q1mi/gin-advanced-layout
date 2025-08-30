package middleware

import (
	"strings"

	"github.com/q1mi/gin-advanced-layout/api"

	"github.com/q1mi/gin-advanced-layout/pkg/jwt"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	tokenPrefix = "Bearer "

	CtxKeyUserID = "userId" // 用户ID上下文 key

)

func Auth(jwtService *jwt.JWT, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头中获取 token
		authorizationValue := c.GetHeader("Authorization")
		if len(authorizationValue) == 0 || !strings.HasPrefix(authorizationValue, tokenPrefix) {
			api.ResponseError(c, api.CodeNeedLogin)
			c.Abort()
			return
		}
		// 判断token是否合法
		if len(authorizationValue) <= 7 || !strings.HasPrefix(authorizationValue, tokenPrefix) {
			api.ResponseError(c, api.CodeInvalidToken)
			c.Abort()
			return
		}
		tokenString := strings.TrimPrefix(authorizationValue, tokenPrefix)
		// 解析token，获取claims
		claims, err := jwtService.ParseAccessToken(tokenString)
		if err != nil {
			logger.Sugar().Debugf("parse access token error: %v", err)
			api.ResponseError(c, api.CodeInvalidToken)
			c.Abort()
			return
		}
		c.Set(CtxKeyUserID, claims.UserId)
		c.Next()
	}
}
