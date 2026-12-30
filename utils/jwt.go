package utils

import (
	"errors"
	"time"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	AgentID uint `json:"agent_id"`
	Codename string `json:"codename"`
	House string `json:"house"`
	jwt.RegisteredClaims
}

func GenerateToken(agentID uint, codename string, house string, secret []byte) (string, error) {
	claims := Claims{
		AgentID: agentID,
		Codename: codename,
		House: house,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}
	unsignedToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)
	return unsignedToken.SignedString(secret)
}

func ParseToken(tokenString string, secret []byte) (*Claims, error) {
	var claims Claims
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}
	return &claims, nil
}