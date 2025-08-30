package snowflake

import (
	"fmt"
	"time"

	"github.com/sony/sonyflake/v2"
	"github.com/spf13/viper"
)

type Snowflake struct {
	node *sonyflake.Sonyflake
}

// NewSnowflake 创建 Snowflake 实例
func NewSnowflake(viper *viper.Viper) (*Snowflake, error) {
	// 完成 *sonyflake.Sonyflake 的初始化
	// 1. 读取配置文件中的起始时间
	st, err := time.Parse(time.DateOnly, viper.GetString("snowflake.start_time"))
	if err != nil {
		return nil, fmt.Errorf("parse start time failed, err:%w", err)
	}
	settings := sonyflake.Settings{
		StartTime: st,
		MachineID: func() (int, error) {
			return viper.GetInt("snowflake.machine_id"), nil
		},
		CheckMachineID: func(int) bool { return true },
	}
	node, err := sonyflake.New(settings)
	if err != nil {
		return nil, fmt.Errorf("init sonyflake failed, err:%w", err)
	}
	return &Snowflake{node: node}, nil
}

func (s *Snowflake) NextID() (int64, error) {
	return s.node.NextID()
}
