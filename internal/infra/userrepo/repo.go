package userrepo

import (
	"context"

	"gorm.io/gorm"

	"go-gin-boilerplate/internal/domain/user"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, model *user.User) error {
	return r.db.WithContext(ctx).Create(model).Error
}

func (r *Repository) GetByID(ctx context.Context, id uint) (*user.User, error) {
	var model user.User
	if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	var model user.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}
