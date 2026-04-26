# Go 全栈学习 API

一个面向前端开发者的 Go 后端入门学习项目，包含 RESTful API 设计 + JWT 认证鉴权。

## 项目结构

```
go-learn-api/
├── main.go              # 入口文件（类比前端的 main.ts）
├── go.mod               # 依赖管理（类比 package.json）
├── config/
│   └── config.go        # 配置常量（类比 .env 文件）
├── model/
│   ├── user.go          # 用户模型（类比 TypeScript interface）
│   ├── todo.go          # 待办模型
│   └── response.go      # 统一响应格式
├── handler/
│   ├── auth.go          # 认证相关接口（注册/登录）
│   └── todo.go          # 待办 CRUD 接口
├── middleware/
│   └── auth.go          # JWT 认证中间件（类比 axios 拦截器）
├── router/
│   └── router.go        # 路由配置（类比 vue-router）
└── utils/
    └── jwt.go           # JWT 工具函数
```

## 快速开始

### 1. 安装 Go

```bash
# macOS（推荐用 Homebrew）
brew install go

# 验证安装
go version
```

### 2. 安装依赖并运行

```bash
cd /Users/zhanghuixian/store/test/go-learn-api

# 下载依赖（类比 npm install）
go mod tidy

# 运行项目（类比 npm run dev）
go run main.go
```

### 3. 测试接口

用终端 curl 或 Postman / Apifox 测试：

```bash
# 1) 注册用户
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username": "zhangsan", "password": "123456"}'

# 2) 登录（会返回 token）
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "zhangsan", "password": "123456"}'

# 3) 用 token 创建待办（把下面的 YOUR_TOKEN 换成登录返回的 token）
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"title": "学习 Go 语言"}'

# 4) 获取待办列表
curl http://localhost:8080/api/v1/todos \
  -H "Authorization: Bearer YOUR_TOKEN"

# 5) 更新待办（标记完成）
curl -X PUT http://localhost:8080/api/v1/todos/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"completed": true}'

# 6) 删除待办
curl -X DELETE http://localhost:8080/api/v1/todos/1 \
  -H "Authorization: Bearer YOUR_TOKEN"

# 7) 不带 token 访问（会被拦截，返回 401）
curl http://localhost:8080/api/v1/todos
```

---

## RESTful API 是什么？

### 一句话回答

**RESTful 既是一种设计思想，也是一种代码风格。** 更准确地说，它是一组 API 设计约定/规范。

### 详细解释

REST（Representational State Transfer）是 2000 年 Roy Fielding 在博士论文中提出的架构风格。RESTful API 是遵循这种风格设计的 HTTP 接口。

### 核心原则

| 原则 | 说明 | 举例 |
|------|------|------|
| **资源用名词** | URL 表示资源，不包含动词 | `/todos` 而不是 `/getTodos` |
| **用 HTTP 方法表示操作** | GET=查，POST=增，PUT=改，DELETE=删 | `DELETE /todos/1` 而不是 `POST /deleteTodo` |
| **复数名词** | 资源名用复数 | `/todos` 而不是 `/todo` |
| **版本控制** | URL 中加版本号 | `/api/v1/todos` |
| **正确使用状态码** | 200成功，201创建，404未找到，401未认证 | 见下方表格 |

### 对比：非 RESTful vs RESTful

```
❌ 非 RESTful（你在公司可能见过的写法）:
POST /api/addTodo           → 创建
POST /api/getTodoList       → 查列表
POST /api/getTodoById       → 查单个
POST /api/updateTodo        → 更新
POST /api/deleteTodo        → 删除
（所有接口都用 POST，URL 里全是动词）

✅ RESTful:
POST   /api/v1/todos        → 创建
GET    /api/v1/todos        → 查列表
GET    /api/v1/todos/1      → 查单个
PUT    /api/v1/todos/1      → 更新
DELETE /api/v1/todos/1      → 删除
（用 HTTP 方法区分操作，URL 只有资源名词）
```

### HTTP 状态码速查

| 状态码 | 含义 | 使用场景 |
|--------|------|----------|
| 200 | OK | 查询/更新成功 |
| 201 | Created | 创建资源成功 |
| 204 | No Content | 删除成功（无返回体） |
| 400 | Bad Request | 参数错误 |
| 401 | Unauthorized | 未登录/token 无效 |
| 403 | Forbidden | 已登录但无权限 |
| 404 | Not Found | 资源不存在 |
| 409 | Conflict | 资源冲突（如用户名重复） |
| 500 | Internal Server Error | 服务器内部错误 |

### 为什么要用 RESTful？

1. **统一规范** —— 前后端沟通成本低，看到 `DELETE /todos/1` 就知道是删除
2. **语义清晰** —— HTTP 方法本身就表达了意图
3. **前端友好** —— axios 天然支持 `get/post/put/delete` 方法
4. **行业标准** —— 大部分公司和开源项目都遵循这个规范

---

## JWT 认证鉴权是什么？

### 一张图理解整个流程

```
┌──────────┐                         ┌──────────┐
│  前端     │                         │  后端     │
│ (Vue)    │                         │  (Go)    │
└────┬─────┘                         └────┬─────┘
     │                                    │
     │  1. POST /login {user, pass}       │
     │ ──────────────────────────────────→ │
     │                                    │ 2. 验证用户名密码
     │                                    │ 3. 生成 JWT token
     │  4. 返回 { token: "eyJhbG..." }    │
     │ ←────────────────────────────────── │
     │                                    │
     │  5. 前端保存 token                  │
     │     localStorage.setItem(token)    │
     │                                    │
     │  6. 后续请求带上 token              │
     │     headers: {                     │
     │       Authorization: Bearer xxx    │
     │     }                              │
     │ ──────────────────────────────────→ │
     │                                    │ 7. 中间件验证 token
     │                                    │ 8. 解析出 userId
     │                                    │ 9. 处理业务逻辑
     │  10. 返回数据                       │
     │ ←────────────────────────────────── │
```

### JWT Token 长什么样？

```
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOjEsInVzZXJuYW1lIjoiemhhbmdzYW4ifQ.xxxxx
│──────── Header ─────────│──────── Payload ────────│── Signature ──│

Header:    算法信息（用什么方式加密）
Payload:   载荷数据（userId, username, 过期时间等）
Signature: 签名（防篡改，用服务器密钥生成）
```

### 关键概念映射

| 概念 | 前端你已经知道的 | 后端要做的 |
|------|-----------------|-----------|
| 发 token | 登录后存 token | 登录成功后生成 token |
| 带 token | axios 拦截器自动加 header | 中间件从 header 取出并验证 |
| 过期处理 | 401 时跳转登录页 | 设置过期时间，过期返回 401 |
| 权限控制 | 路由守卫 beforeEach | 中间件 AuthMiddleware |

---

## 代码阅读建议

按以下顺序阅读代码，循序渐进：

1. **`main.go`** → 程序入口，了解项目启动流程
2. **`config/config.go`** → 配置，简单易懂
3. **`model/`** → 数据模型定义，类比 TypeScript interface
4. **`router/router.go`** → 路由配置，类比 vue-router
5. **`handler/auth.go`** → 注册/登录逻辑
6. **`utils/jwt.go`** → JWT 生成和解析
7. **`middleware/auth.go`** → 认证中间件，理解请求拦截
8. **`handler/todo.go`** → CRUD 操作，核心业务逻辑

---

## 后续学习方向

学完这个项目后，可以继续：

1. **接入数据库** —— 用 GORM 连接 MySQL/PostgreSQL，替换内存存储
2. **密码加密** —— 用 bcrypt 加密密码，不再明文存储
3. **参数校验** —— 更完善的请求参数验证
4. **分页查询** —— `GET /todos?page=1&pageSize=10`
5. **CORS 跨域** —— 让前端项目能调用后端接口
6. **文件上传** —— 处理图片/文件上传
7. **Docker 部署** —— 容器化部署
8. **写单元测试** —— Go 内置 testing 包
