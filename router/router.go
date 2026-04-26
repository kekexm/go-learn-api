package router

import (
	"go-learn-api/handler"
	"go-learn-api/middleware"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowedOrigins := []string{"http://localhost:5173", "http://localhost:4173"}
		for _, o := range allowedOrigins {
			if strings.EqualFold(origin, o) {
				c.Header("Access-Control-Allow-Origin", origin)
				break
			}
		}
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		c.Header("Access-Control-Max-Age", "86400")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// SetupRouter 配置路由
// 类比前端 Vue Router 的路由配置
func SetupRouter() *gin.Engine {
	r := gin.Default() // 默认带 Logger 和 Recovery 中间件
	r.Use(corsMiddleware())

	// ---------- API 版本分组 ----------
	// /api/v1 是 RESTful 的最佳实践：加版本号方便后续升级
	// 类比前端：baseURL = '/api/v1'
	v1 := r.Group("/api/v1")
	{
		// ---- 公开路由（不需要登录） ----
		// 类比前端路由配置中 meta: { requiresAuth: false } 的路由
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handler.Register) // 注册
			auth.POST("/login", handler.Login)        // 登录
		}

		// ---- 需要认证的路由 ----
		// 类比前端路由守卫 beforeEach 里判断 token
		authorized := v1.Group("")
		authorized.Use(middleware.AuthMiddleware())
		{
			authorized.GET("/auth/profile", handler.GetProfile) // 获取个人信息

			// RESTful 资源路由：todos
			// 注意 URL 中用复数名词 todos，而不是 todo
			todos := authorized.Group("/todos")
			{
				todos.GET("", handler.ListTodos)       // 获取列表
				todos.GET("/:id", handler.GetTodo)      // 获取单个
				todos.POST("", handler.CreateTodo)      // 创建
				todos.PUT("/:id", handler.UpdateTodo)   // 更新
				todos.DELETE("/:id", handler.DeleteTodo) // 删除
			}
		}
	}

	return r
}
