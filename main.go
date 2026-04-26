package main

import (
	"fmt"
	"go-learn-api/config"
	"go-learn-api/router"
	"log"
)

func main() {
	r := router.SetupRouter()

	fmt.Println("========================================")
	fmt.Println("  Go 全栈学习 API 服务启动成功！")
	fmt.Printf("  监听地址: http://localhost%s\n", config.ServerPort)
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("可用接口：")
	fmt.Println("  POST   /api/v1/auth/register  - 注册")
	fmt.Println("  POST   /api/v1/auth/login     - 登录")
	fmt.Println("  GET    /api/v1/auth/profile   - 个人信息（需登录）")
	fmt.Println("  GET    /api/v1/todos           - 待办列表（需登录）")
	fmt.Println("  GET    /api/v1/todos/:id       - 待办详情（需登录）")
	fmt.Println("  POST   /api/v1/todos           - 创建待办（需登录）")
	fmt.Println("  PUT    /api/v1/todos/:id       - 更新待办（需登录）")
	fmt.Println("  DELETE /api/v1/todos/:id       - 删除待办（需登录）")

	if err := r.Run(config.ServerPort); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
