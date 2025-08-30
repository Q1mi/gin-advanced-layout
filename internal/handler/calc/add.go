package calc

import (
	"github.com/gin-gonic/gin"
	"github.com/q1mi/gin-advanced-layout/api"
	v1 "github.com/q1mi/gin-advanced-layout/api/calc/v1"
	"github.com/q1mi/gin-advanced-layout/internal/biz/calc"
	"go.uber.org/zap"
)

// Handler 计算处理器
type Handler struct {
	calcService calc.Service
	logger      *zap.Logger
}

// NewHandler 创建计算处理器
func NewHandler(calcService calc.Service, logger *zap.Logger) *Handler {
	return &Handler{
		calcService: calcService,
		logger:      logger,
	}
}

// Add 加法处理函数
func (h *Handler) Add(c *gin.Context) {
	var req v1.Req
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("bind request params failed", zap.Error(err))
		api.ResponseError(c, api.CodeInvalidParam)
		return
	}
	
	// 调用业务逻辑层执行加法运算
	result, err := h.calcService.Add(c.Request.Context(), req.X, req.Y)
	if err != nil {
		h.logger.Error("perform addition failed", 
			zap.Int("x", req.X), 
			zap.Int("y", req.Y), 
			zap.Error(err))
		api.ResponseError(c, api.CodeServerBusy)
		return
	}
	
	ret := v1.Resp{
		Result: result,
	}
	api.ResponseSuccess(c, ret)
}
