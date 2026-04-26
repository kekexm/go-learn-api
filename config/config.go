package config

import "time"

const (
	ServerPort      = ":8080"
	JWTSecret       = "my-secret-key-for-learning" // 学习用，生产环境应该从环境变量读取
	JWTExpire       = 24 * time.Hour
	JWTIssuer       = "go-learn-api"
)
