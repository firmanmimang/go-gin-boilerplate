package handlers

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"go-gin-boilerplate/internal/domain/user"
)

func signToken(secret []byte, u *user.User, tokenType string, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub":   u.ID,
		"email": u.Email,
		"typ":   tokenType,
		"exp":   time.Now().Add(ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}
