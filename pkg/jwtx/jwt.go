package jwtx

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 定义JWT的自定义声明结构体，包含用户ID和用户名
type Claims struct {
	Uid                  uint   `json:"uid"`      // 用户ID
	Username             string `json:"username"` // 用户名
	Role                 string `json:"role"`     // 权限
	jwt.RegisteredClaims        // 继承标准的JWT注册声明
}

// GenerateToken 生成JWT token，接受用户ID、用户名、密钥和过期时间作为参数，返回生成的JWT字符串或错误
func GenerateToken(uid uint, username, role, secrect string, expire int) (string, error) {
	claims := Claims{
		Uid:      uid,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{ // 继承标准的JWT注册声明
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(time.Duration(expire) * time.Second),
			), // 设置过期时间
			IssuedAt: jwt.NewNumericDate(time.Now()), // 设置签发时间
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) // 创建一个新的JWT token，使用HS256签名方法，并将claims作为负载
	return token.SignedString([]byte(secrect))                 // 使用提供的密钥对token进行签名，并返回生成的JWT字符串
}

// ParseToken 解析JWT token，接受JWT字符串和密钥作为参数，返回解析后的Claims结构体或错误
func ParseToken(tokenString, secrect string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secrect), nil // 提供密钥用于验证token的签名
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid { // 验证token的有效性，并将claims断言为自定义的Claims类型
		return claims, nil
	}
	return nil, jwt.ErrSignatureInvalid // 如果token无效或签名不正确，返回签名无效错误
}
