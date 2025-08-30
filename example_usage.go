package main

import (
	"fmt"
	"log"

	"github.com/q1mi/gin-advanced-layout/internal/conf"
	"github.com/q1mi/gin-advanced-layout/pkg/jwt"
	"github.com/q1mi/gin-advanced-layout/pkg/snowflake"
)

// 这个文件展示了如何使用改造后的JWT和Snowflake模块
func main() {
	// 加载配置
	cfg := conf.Load("./config/config.yaml")

	// 创建JWT实例
	jwtService := jwt.NewJWT(cfg)
	
	// 创建Snowflake实例
	snowflakeService, err := snowflake.NewSnowflake(cfg)
	if err != nil {
		log.Fatalf("create snowflake service failed: %v", err)
	}

	// 使用JWT生成token
	accessToken, err := jwtService.GenAccessToken(123, "testuser")
	if err != nil {
		log.Fatalf("generate access token failed: %v", err)
	}
	fmt.Printf("Generated access token: %s\n", accessToken)

	// 解析token
	claims, err := jwtService.ParseAccessToken(accessToken)
	if err != nil {
		log.Fatalf("parse access token failed: %v", err)
	}
	fmt.Printf("Parsed claims: UserID=%d, Username=%s\n", claims.UserId, claims.Username)

	// 使用Snowflake生成ID
	id, err := snowflakeService.NextID()
	if err != nil {
		log.Fatalf("generate snowflake id failed: %v", err)
	}
	fmt.Printf("Generated snowflake ID: %d\n", id)
}