package utils

import (
	"go-learn-api/config"
	"fmt"
	"time"
	"github.com/golang-jwt/jwt/v5"
)

// Claims 自定义 JWT 载荷 —— 类比前端 token 解码后拿到的 payload
type Claims struct {
	UserID   int    `json:"userId"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken 生成 JWT token
// 类比：后端登录成功后生成 token，前端拿到后存到 localStorage
func GenerateToken(userID int, username string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.JWTExpire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    config.JWTIssuer,
		},
	}
	fmt.Println(config.JWTSecret)
	fmt.Println("========================================")
	fmt.Println(claims)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.JWTSecret))
}

// ParseToken 解析并验证 JWT token
// 类比：前端请求带上 token，后端拦截器验证 token 是否有效
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrSignatureInvalid
}
