package handler

import (
	"go-learn-api/model"
	"go-learn-api/utils"
	"net/http"
	"sync"
"fmt"
	"github.com/gin-gonic/gin"
)

// ---------- 内存存储（学习用，生产环境用数据库） ----------

var (
	users     = []model.User{}       // 用户列表
	userMu    sync.RWMutex           // 读写锁，防止并发问题
	userIDSeq = 0                    // 自增 ID
)

// Register 用户注册
// POST /api/v1/auth/register
func Register(c *gin.Context) {
	var req model.RegisterRequest

	// ShouldBindJSON: 把请求体的 JSON 解析到结构体
	// 类比前端：const { username, password } = req.body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "参数错误: "+err.Error()))
		return
	}

	userMu.Lock()
	defer userMu.Unlock()

	// 检查用户名是否已存在
	for _, u := range users {
		if u.Username == req.Username {
			c.JSON(http.StatusConflict, model.Error(409, "用户名已存在"))
			return
		}
	}
	fmt.Println("*****************************")
	fmt.Println(users)
	userIDSeq++
	user := model.User{
		ID:       userIDSeq,
		Username: req.Username,
		Password: req.Password, // 学习阶段明文存储，生产环境必须用 bcrypt 加密
	}
	users = append(users, user)

	c.JSON(http.StatusCreated, model.Success(gin.H{
		"id":       user.ID,
		"username": user.Username,
	}))
}

// Login 用户登录，返回 JWT token
// POST /api/v1/auth/login
func Login(c *gin.Context) {
	var req model.LoginRequest
	fmt.Println("*************req****************")
	fmt.Println(req)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "参数错误: "+err.Error()))
		return
	}
	fmt.Println(req.Username)
	fmt.Println(req.Password)
	fmt.Println(users)
	fmt.Println("*************req end****************")
	userMu.RLock()
	defer userMu.RUnlock()

	for _, u := range users {
		if u.Username == req.Username && u.Password == req.Password {
			token, err := utils.GenerateToken(u.ID, u.Username)
			if err != nil {
				c.JSON(http.StatusInternalServerError, model.Error(500, "生成 token 失败"))
				return
			}
			// 返回 token 给前端
			// 前端拿到后：localStorage.setItem('token', res.data.token)
			c.JSON(http.StatusOK, model.Success(gin.H{
				"token":    token,
				"username": u.Username,
			}))
			return
		}
	}

	c.JSON(http.StatusUnauthorized, model.Error(401, "用户名或密码错误"))
}

// GetProfile 获取当前登录用户信息（需要认证）
// GET /api/v1/auth/profile
func GetProfile(c *gin.Context) {
	userId, _ := c.Get("userId")
	username, _ := c.Get("username")

	c.JSON(http.StatusOK, model.Success(gin.H{
		"userId":   userId,
		"username": username,
	}))
}
