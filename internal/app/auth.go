package app

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
	"gocore/internal/domain"
)

type JWTAuth struct {
	secret string
}

func NewJWTAuth(secret string) domain.AuthManager {
	return &JWTAuth{secret: secret}
}

func (j *JWTAuth) GenerateToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.secret))
}

func (j *JWTAuth) ValidateToken(tokenStr string) (interface{}, error) {
	return jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(j.secret), nil
	})
}
