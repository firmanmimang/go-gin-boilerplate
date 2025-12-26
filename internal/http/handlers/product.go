package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"go-gin-boilerplate/internal/domain/product"
	"go-gin-boilerplate/internal/http/dto"
)

type ProductHandler struct {
	service product.Service
}

func NewProductHandler(service product.Service) *ProductHandler {
	return &ProductHandler{service: service}
}

func RegisterProductRoutes(router *gin.RouterGroup, service product.Service) {
	handler := NewProductHandler(service)
	router.POST("", handler.Create)
	router.GET("/:id", handler.GetByID)
}

func (h *ProductHandler) Create(ctx *gin.Context) {
	var req dto.CreateProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "invalid request"})
		return
	}

	createdProduct, err := h.service.Create(ctx, req.Name, req.Price)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to create product"})
		return
	}

	ctx.JSON(http.StatusCreated, dto.ProductResponseFromModel(createdProduct))
}

func (h *ProductHandler) GetByID(ctx *gin.Context) {
	idValue, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "invalid id"})
		return
	}

	foundProduct, err := h.service.GetByID(ctx, uint(idValue))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, dto.ErrorResponse{Message: "product not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "failed to fetch product"})
		return
	}

	ctx.JSON(http.StatusOK, dto.ProductResponseFromModel(foundProduct))
}
