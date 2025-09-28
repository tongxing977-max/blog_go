package main

import (
	"fmt"
	"star_blog/config"
)

func test() {
	cfg := config.Load()

	fmt.Printf("=== 数据库配置 ===\n")
	fmt.Printf("Host: %s\n", cfg.Database.Host)
	fmt.Printf("Port: %s\n", cfg.Database.Port)
	fmt.Printf("User: %s\n", cfg.Database.User)
	fmt.Printf("Password: %s\n", cfg.Database.Password)
	fmt.Printf("Database: %s\n", cfg.Database.Name)

	fmt.Printf("\n=== Redis配置 ===\n")
	fmt.Printf("Host: %s\n", cfg.Redis.Host)
	fmt.Printf("Port: %s\n", cfg.Redis.Port)

	// 构建DSN字符串查看
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
	)
	fmt.Printf("\n=== DSN字符串 ===\n")
	fmt.Printf("%s\n", dsn)
}