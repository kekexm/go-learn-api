package handler

import (
	"go-learn-api/model"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

// ---------- 内存存储 ----------

var (
	todos     = []model.Todo{}
	todoMu    sync.RWMutex
	todoIDSeq = 0
)

// ============================================================
// 以下是 RESTful API 的 CRUD 操作
// RESTful 核心思想：用 HTTP 方法（动词）操作资源（名词）
//
// 对比非 RESTful 的写法：
//   非 REST:  POST /api/addTodo         → REST: POST   /api/v1/todos
//   非 REST:  POST /api/getTodoList     → REST: GET    /api/v1/todos
//   非 REST:  POST /api/getTodoById     → REST: GET    /api/v1/todos/:id
//   非 REST:  POST /api/updateTodo      → REST: PUT    /api/v1/todos/:id
//   非 REST:  POST /api/deleteTodo      → REST: DELETE /api/v1/todos/:id
// ============================================================

// ListTodos 获取当前用户的所有待办
// GET /api/v1/todos
func ListTodos(c *gin.Context) {
	userID := c.GetInt("userId")

	todoMu.RLock()
	defer todoMu.RUnlock()

	result := []model.Todo{}
	for _, t := range todos {
		if t.UserID == userID {
			result = append(result, t)
		}
	}

	c.JSON(http.StatusOK, model.Success(result))
}

// GetTodo 获取单个待办
// GET /api/v1/todos/:id
func GetTodo(c *gin.Context) {
	userID := c.GetInt("userId")
	id, err := strconv.Atoi(c.Param("id")) // 从 URL 路径参数获取 id
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "id 参数无效"))
		return
	}

	todoMu.RLock()
	defer todoMu.RUnlock()

	for _, t := range todos {
		if t.ID == id && t.UserID == userID {
			c.JSON(http.StatusOK, model.Success(t))
			return
		}
	}

	c.JSON(http.StatusNotFound, model.Error(404, "待办不存在"))
}

// CreateTodo 创建待办
// POST /api/v1/todos
func CreateTodo(c *gin.Context) {
	userID := c.GetInt("userId")
	var req model.CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "参数错误: "+err.Error()))
		return
	}

	todoMu.Lock()
	defer todoMu.Unlock()

	todoIDSeq++
	todo := model.Todo{
		ID:        todoIDSeq,
		UserID:    userID,
		Title:     req.Title,
		Completed: false,
	}
	todos = append(todos, todo)

	// 201 Created: RESTful 规范中，创建资源成功应返回 201，而不是 200
	c.JSON(http.StatusCreated, model.Success(todo))
}

// UpdateTodo 更新待办
// PUT /api/v1/todos/:id
func UpdateTodo(c *gin.Context) {
	userID := c.GetInt("userId")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "id 参数无效"))
		return
	}

	var req model.UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "参数错误: "+err.Error()))
		return
	}

	todoMu.Lock()
	defer todoMu.Unlock()

	for i, t := range todos {
		if t.ID == id && t.UserID == userID {
			if req.Title != nil {
				todos[i].Title = *req.Title
			}
			if req.Completed != nil {
				todos[i].Completed = *req.Completed
			}
			c.JSON(http.StatusOK, model.Success(todos[i]))
			return
		}
	}

	c.JSON(http.StatusNotFound, model.Error(404, "待办不存在"))
}

// DeleteTodo 删除待办
// DELETE /api/v1/todos/:id
func DeleteTodo(c *gin.Context) {
	userID := c.GetInt("userId")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Error(400, "id 参数无效"))
		return
	}

	todoMu.Lock()
	defer todoMu.Unlock()

	for i, t := range todos {
		if t.ID == id && t.UserID == userID {
			todos = append(todos[:i], todos[i+1:]...)
			// 204 No Content: RESTful 规范中，删除成功可返回 204（无返回体）
			// 这里为了学习方便返回 200 + 消息
			c.JSON(http.StatusOK, model.SuccessMessage("删除成功"))
			return
		}
	}

	c.JSON(http.StatusNotFound, model.Error(404, "待办不存在"))
}
