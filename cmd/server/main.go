package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/q1mi/gin-advanced-layout/internal/app"
	"github.com/q1mi/gin-advanced-layout/internal/conf"
	"go.uber.org/zap"
)

var confPath = flag.String("conf", "./config/config.yaml", "配置文件路径")

func main() {
	// 加载配置
	flag.Parse()
	cfg := conf.Load(*confPath)

	// 使用Wire创建应用实例
	server, cleanup, err := app.NewApp(cfg)
	if err != nil {
		log.Fatalf("init app failed: %v", err)
	}
	defer cleanup()

	// 记录服务启动
	zap.L().Info("starting HTTP server", zap.Int("port", cfg.GetInt("server.port")))

	// 启动服务
	if err := server.Run(fmt.Sprintf(":%d", cfg.GetInt("server.port"))); err != nil {
		zap.L().Fatal("server run failed", zap.Error(err))
	}
}
