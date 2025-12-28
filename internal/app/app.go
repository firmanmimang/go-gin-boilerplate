package app

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"go-gin-boilerplate/internal/domain/auth"
	"go-gin-boilerplate/internal/domain/product"
	"go-gin-boilerplate/internal/domain/user"
	"go-gin-boilerplate/internal/http"
	"go-gin-boilerplate/internal/infra/authrepo"
	"go-gin-boilerplate/internal/infra/db"
	"go-gin-boilerplate/internal/infra/productrepo"
	"go-gin-boilerplate/internal/infra/userrepo"
)

type App struct {
	Router *gin.Engine
	DB     *gorm.DB
}

func New() (*App, error) {
	driver := os.Getenv("DATABASE_DRIVER")
	log.Printf("%s", driver)
	if driver == "" {
		driver = "sqlite"
	}

	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" && driver == "sqlite" {
		dsn = "file::memory:?cache=shared"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret"
	}

	database, err := db.New(driver, dsn)
	if err != nil {
		return nil, err
	}

	if err := database.AutoMigrate(&user.User{}, &product.Product{}, &auth.RefreshToken{}); err != nil {
		return nil, err
	}

	userRepository := userrepo.New(database)
	userService := user.NewService(userRepository)
	productRepository := productrepo.New(database)
	productService := product.NewService(productRepository)
	authRepository := authrepo.New(database)

	router := http.NewRouter(userService, productService, authRepository, jwtSecret)

	return &App{
		Router: router,
		DB:     database,
	}, nil
}

func (a *App) Run(addr string) error {
	return a.Router.Run(addr)
}
