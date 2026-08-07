package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"go-container/app/config"
	"go-container/app/models"
)

var jwtSecret = []byte(config.SECRET_KEY)

type Claims struct {
	Username string      `json:"username"`
	Role     models.Role `json:"role"`
	jwt.RegisteredClaims
}

func GenerateToken(username string, role models.Role) (string, error) {
	expiry := time.Now().Add(24 * time.Hour)
	claims := Claims{
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expiry)},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}
