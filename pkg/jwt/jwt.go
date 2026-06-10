package jwt

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("default-secret")
func SetSecret(s string) { secret = []byte(s) }

func Generate(userID int64, tenantID int64, role string, expireHours int) (string, error) {
	claims := jwt.MapClaims{"user_id": userID, "tenant_id": tenantID, "role": role,
		"exp": time.Now().Add(time.Duration(expireHours) * time.Hour).Unix(), "iat": time.Now().Unix()}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func Parse(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) { return secret, nil })
	if err != nil { return nil, err }
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid { return claims, nil }
	return nil, jwt.ErrSignatureInvalid
}
