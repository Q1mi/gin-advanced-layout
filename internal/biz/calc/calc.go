package calc

import (
	"context"

	"github.com/q1mi/gin-advanced-layout/internal/data/calc"
	"go.uber.org/zap"
)

// Service 计算业务逻辑接口
type Service interface {
	Add(ctx context.Context, x, y int) (int, error)
}

// service 计算业务逻辑实现
type service struct {
	calcRepo calc.Repository
	logger   *zap.Logger
}

// NewService 创建计算业务逻辑服务
func NewService(calcRepo calc.Repository, logger *zap.Logger) Service {
	return &service{
		calcRepo: calcRepo,
		logger:   logger,
	}
}

// Add 执行加法运算
func (s *service) Add(ctx context.Context, x, y int) (int, error) {
	// 业务逻辑处理，目前只是简单的加法
	result := x + y
	
	// 记录日志
	s.logger.Info("perform addition operation",
		zap.Int("x", x),
		zap.Int("y", y),
		zap.Int("result", result),
	)
	
	// 如果需要保存计算记录到数据库，可以调用repository方法
	// if err := s.calcRepo.SaveCalculation(ctx, x, y, result); err != nil {
	// 	s.logger.Error("failed to save calculation record", zap.Error(err))
	// 	return 0, err
	// }
	
	return result, nil
}