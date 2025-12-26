package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"go-gin-boilerplate/internal/http/dto"
)

const AuthUserIDKey = "auth_user_id"

func JWTAuth(secret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "missing auth header"})
			ctx.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid auth header"})
			ctx.Abort()
			return
		}

		tokenStr := parts[1]
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid token"})
			ctx.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid token claims"})
			ctx.Abort()
			return
		}

		if typ, ok := claims["typ"].(string); !ok || typ != "access" {
			ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid token type"})
			ctx.Abort()
			return
		}

		ctx.Set(AuthUserIDKey, claims["sub"])
		ctx.Next()
	}
}
