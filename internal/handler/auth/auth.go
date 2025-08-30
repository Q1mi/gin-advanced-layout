package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/q1mi/gin-advanced-layout/api"
	"github.com/q1mi/gin-advanced-layout/pkg/jwt"
	"go.uber.org/zap"
)

type Handler struct {
	jwtService *jwt.JWT
	logger     *zap.Logger
}

func NewHandler(jwtService *jwt.JWT, logger *zap.Logger) *Handler {
	return &Handler{
		jwtService: jwtService,
		logger:     logger,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	UserID       int64  `json:"user_id"`
	Username     string `json:"username"`
}

// Login 用户登录
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("bind login request failed", zap.Error(err))
		api.ResponseError(c, api.CodeInvalidParam)
		return
	}

	// 这里应该验证用户名密码，查询数据库等
	// 为了演示，我们简单验证用户名密码
	if req.Username != "admin" || req.Password != "123456" {
		h.logger.Warn("login failed", zap.String("username", req.Username))
		api.ResponseErrorWithMsg(c, api.CodeInvalidParam, "用户名或密码错误")
		return
	}

	// 假设用户ID为1
	userID := int64(1)

	// 生成访问令牌
	accessToken, err := h.jwtService.GenAccessToken(userID, req.Username)
	if err != nil {
		h.logger.Error("generate access token failed", zap.Error(err))
		api.ResponseError(c, api.CodeServerBusy)
		return
	}

	// 生成刷新令牌
	refreshToken, err := h.jwtService.GenRefreshToken(userID, req.Username)
	if err != nil {
		h.logger.Error("generate refresh token failed", zap.Error(err))
		api.ResponseError(c, api.CodeServerBusy)
		return
	}

	h.logger.Info("user login success", zap.String("username", req.Username), zap.Int64("user_id", userID))

	api.ResponseSuccess(c, LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		UserID:       userID,
		Username:     req.Username,
	})
}