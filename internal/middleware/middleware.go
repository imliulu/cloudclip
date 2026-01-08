package middleware

import (
	"cloudclip/internal/consts"
	"fmt"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/golang-jwt/jwt/v5"
)

var bearerPrefix = "Bearer "

func CheckLogin(r *ghttp.Request) {
	// 获取到Bearer token
	var tokenString = r.Header.Get("Authorization")

	// 检查Authorization头部是否存在
	if tokenString == "" {
		r.Response.WriteStatus(http.StatusUnauthorized)
		r.Exit()
		return
	}

	// 检查是否以Bearer前缀开始
	if !strings.HasPrefix(tokenString, bearerPrefix) {
		r.Response.WriteStatus(http.StatusUnauthorized)
		r.Exit()
		return
	}

	// 截取Bearer后面的token值
	tokenString = tokenString[len(bearerPrefix):]

	// 验证token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(consts.JwtKey), nil
	})

	// 检查解析错误
	if err != nil {
		r.Response.WriteStatus(http.StatusUnauthorized)
		r.Exit()
		return
	}

	// 检查token有效性
	if !token.Valid {
		r.Response.WriteStatus(http.StatusUnauthorized)
		r.Exit()
		return
	}

	r.Middleware.Next()
}
