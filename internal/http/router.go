package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-gin-boilerplate/internal/domain/auth"
	"go-gin-boilerplate/internal/domain/product"
	"go-gin-boilerplate/internal/domain/user"
	"go-gin-boilerplate/internal/http/handlers"
	"go-gin-boilerplate/internal/http/middleware"
)

func NewRouter(userService user.Service, productService product.Service, authRepository auth.Repository, jwtSecret string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())

	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	api := router.Group("/api/v1")
	handlers.RegisterAuthRoutes(api.Group("/auth"), userService, authRepository, jwtSecret)

	protected := api.Group("")
	protected.Use(middleware.JWTAuth(jwtSecret))
	handlers.RegisterUserRoutes(protected.Group("/users"), userService)
	handlers.RegisterProductRoutes(protected.Group("/products"), productService)

	return router
}
