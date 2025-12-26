package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"go-gin-boilerplate/internal/domain/user"
	"go-gin-boilerplate/internal/http/dto"
)

type UserHandler struct {
	service user.Service
}

func NewUserHandler(service user.Service) *UserHandler {
	return &UserHandler{service: service}
}

func RegisterUserRoutes(router *gin.RouterGroup, service user.Service) {
	handler := NewUserHandler(service)
	router.GET("/:id", handler.GetByID)
}

func (h *UserHandler) Create(ctx *gin.Context) {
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

func (h *UserHandler) GetByID(ctx *gin.Context) {
	idValue, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "invalid id"})
		return
	}

	foundUser, err := h.service.GetByID(ctx, uint(idValue))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, dto.ErrorResponse{Message: "user not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to fetch user"})
		return
	}

	ctx.JSON(http.StatusOK, dto.UserResponseFromModel(foundUser))
}
