package utils

import (
	"cloudclip/internal/consts"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JwtClaims struct {
	UserId   int64  `json:"id"`
	Mobile   string `json:"mobile"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func GenerateToken(UserId int64, mobile, username string) (string, error) {
	nowTime := time.Now()
	expireTime := nowTime.Add(6 * time.Hour)

	uc := JwtClaims{
		UserId:   UserId,
		Mobile:   mobile,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			//ExpiresAt: expireTime.Unix(),
			ExpiresAt: jwt.NewNumericDate(expireTime),
			Issuer:    "cloudclip",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, uc)
	return token.SignedString([]byte(consts.JwtKey))
}

func ParseToken(tokenString string) (*JwtClaims, error) {
	tokenClaims, err := jwt.ParseWithClaims(tokenString, &JwtClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(consts.JwtKey), nil
	})
	if tokenClaims != nil {
		if claims, ok := tokenClaims.Claims.(*JwtClaims); ok && tokenClaims.Valid {
			return claims, nil
		}
	}
	return nil, err
}
