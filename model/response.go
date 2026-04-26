package model

// Response 统一响应格式 —— 类似前端封装的 axios 响应拦截器统一返回格式
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"` // omitempty: 如果 data 为空则不返回该字段
}

func Success(data interface{}) Response {
	return Response{Code: 200, Message: "success", Data: data}
}

func SuccessMessage(msg string) Response {
	return Response{Code: 200, Message: msg}
}

func Error(code int, msg string) Response {
	return Response{Code: code, Message: msg}
}
