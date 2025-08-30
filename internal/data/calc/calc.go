package calc

import (
	"github.com/q1mi/gin-advanced-layout/internal/data"
)

// Repository 计算相关的数据访问接口
type Repository interface {
	// 如果需要记录计算历史，可以添加相关方法
	// SaveCalculation(ctx context.Context, x, y, result int) error
	// GetCalculationHistory(ctx context.Context, limit int) ([]CalculationRecord, error)
}

// repository 计算数据访问实现
type repository struct {
	data *data.Data
}

// NewRepository 创建计算数据访问实现
func NewRepository(data *data.Data) Repository {
	return &repository{
		data: data,
	}
}

// 示例：如果需要保存计算记录到数据库
// type CalculationRecord struct {
// 	ID     int64 `json:"id" gorm:"primarykey"`
// 	X      int   `json:"x"`
// 	Y      int   `json:"y"`
// 	Result int   `json:"result"`
// 	CreatedAt time.Time `json:"created_at"`
// }

// func (r *repository) SaveCalculation(ctx context.Context, x, y, result int) error {
// 	record := &CalculationRecord{
// 		X:      x,
// 		Y:      y,
// 		Result: result,
// 	}
// 	return r.data.DB(ctx).Create(record).Error
// }