package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"go-gin-boilerplate/internal/domain/auth"
	"go-gin-boilerplate/internal/domain/user"
	"go-gin-boilerplate/internal/http/dto"
)

type AuthHandler struct {
	service        user.Service
	refreshRepo    auth.Repository
	jwtSecret      []byte
}

const (
	accessTokenTTL  = time.Hour
	refreshTokenTTL = 7 * 24 * time.Hour
)

func NewAuthHandler(service user.Service, refreshRepo auth.Repository, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		service:     service,
		refreshRepo: refreshRepo,
		jwtSecret:   []byte(jwtSecret),
	}
}

func RegisterAuthRoutes(router *gin.RouterGroup, service user.Service, refreshRepo auth.Repository, jwtSecret string) {
	handler := NewAuthHandler(service, refreshRepo, jwtSecret)
	router.POST("/login", handler.Login)
	router.POST("/register", handler.Register)
	router.POST("/refresh", handler.Refresh)
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "invalid request"})
		return
	}

	authenticatedUser, err := h.service.Authenticate(ctx, req.Email, req.Password)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid credentials"})
		return
	}

	accessToken, err := h.signToken(authenticatedUser, "access", accessTokenTTL)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to sign token"})
		return
	}

	refreshToken, err := h.signToken(authenticatedUser, "refresh", refreshTokenTTL)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to sign token"})
		return
	}

	if err := h.refreshRepo.Create(ctx, &auth.RefreshToken{
		Token:     refreshToken,
		UserID:    authenticatedUser.ID,
		ExpiresAt: time.Now().Add(refreshTokenTTL),
	}); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to store refresh token"})
		return
	}

	ctx.JSON(http.StatusOK, dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

func (h *AuthHandler) Register(ctx *gin.Context) {
	var req dto.CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "invalid request"})
		return
	}

	createdUser, err := h.service.Create(ctx, req.Name, req.Email, req.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to create user"})
		return
	}

	ctx.JSON(http.StatusCreated, dto.UserResponseFromModel(createdUser))
}

func (h *AuthHandler) Refresh(ctx *gin.Context) {
	var req dto.RefreshRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "invalid request"})
		return
	}

	storedToken, err := h.refreshRepo.GetByToken(ctx, req.RefreshToken)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid refresh token"})
		return
	}

	token, err := jwt.Parse(req.RefreshToken, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return h.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid refresh token"})
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid refresh token"})
		return
	}

	if typ, ok := claims["typ"].(string); !ok || typ != "refresh" {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid refresh token"})
		return
	}

	if storedToken.RevokedAt != nil || time.Now().After(storedToken.ExpiresAt) {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid refresh token"})
		return
	}

	foundUser, err := h.service.GetByID(ctx, storedToken.UserID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "invalid refresh token"})
		return
	}

	accessToken, err := h.signToken(&user.User{
		ID:    foundUser.ID,
		Email: foundUser.Email,
	}, "access", accessTokenTTL)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to sign token"})
		return
	}

	newRefreshToken, err := h.signToken(&user.User{
		ID:    foundUser.ID,
		Email: foundUser.Email,
	}, "refresh", refreshTokenTTL)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to sign token"})
		return
	}

	if err := h.refreshRepo.Revoke(ctx, req.RefreshToken); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to rotate refresh token"})
		return
	}

	if err := h.refreshRepo.Create(ctx, &auth.RefreshToken{
		Token:     newRefreshToken,
		UserID:    storedToken.UserID,
		ExpiresAt: time.Now().Add(refreshTokenTTL),
	}); err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to store refresh token"})
		return
	}

	ctx.JSON(http.StatusOK, dto.RefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	})
}

func (h *AuthHandler) signToken(u *user.User, tokenType string, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub":   u.ID,
		"email": u.Email,
		"typ":   tokenType,
		"exp":   time.Now().Add(ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(h.jwtSecret)
}
