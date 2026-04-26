package middleware

import (
	"go-learn-api/model"
	"go-learn-api/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware JWT 认证中间件
// 类比前端的 axios 请求拦截器：每次请求前检查 token 是否存在且有效
//
// 工作流程：
// 1. 从请求头 Authorization 中取出 token
// 2. 验证 token 是否有效
// 3. 有效 → 把用户信息存到上下文，继续处理请求
// 4. 无效 → 返回 401，中断请求
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, model.Error(401, "请求头中缺少 Authorization"))
			c.Abort() // 中断后续处理，类比前端路由守卫 return false
			return
		}

		// Bearer token 格式：Authorization: Bearer xxxxx
		// 前端发请求时：headers: { Authorization: `Bearer ${token}` }
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, model.Error(401, "Authorization 格式错误，应为 Bearer {token}"))
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, model.Error(401, "token 无效或已过期"))
			c.Abort()
			return
		}

		// 把用户信息存到 gin 的上下文中，后续 handler 可以通过 c.Get("userId") 获取
		// 类比 Vue 中 store 存用户信息，组件中通过 useStore() 获取
		c.Set("userId", claims.UserID)
		c.Set("username", claims.Username)
		c.Next() // 继续处理请求
	}
}
