package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"go-container/app/config"
)

var jwtSecret = []byte(config.SECRET_KEY)

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func generateJWTToken(username string) (string, error) {
	expiry := time.Now().Add(24 * time.Hour)
	claims := Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expiry)},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}