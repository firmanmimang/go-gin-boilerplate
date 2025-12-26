package productrepo

import (
	"context"

	"gorm.io/gorm"

	"go-gin-boilerplate/internal/domain/product"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, model *product.Product) error {
	return r.db.WithContext(ctx).Create(model).Error
}

func (r *Repository) GetByID(ctx context.Context, id uint) (*product.Product, error) {
	var model product.Product
	if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
