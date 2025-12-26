package authrepo

import (
	"context"
	"time"

	"gorm.io/gorm"

	"go-gin-boilerplate/internal/domain/auth"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, token *auth.RefreshToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

func (r *Repository) GetByToken(ctx context.Context, token string) (*auth.RefreshToken, error) {
	var model auth.RefreshToken
	if err := r.db.WithContext(ctx).Where("token = ?", token).First(&model).Error; err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *Repository) Revoke(ctx context.Context, token string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&auth.RefreshToken{}).
		Where("token = ?", token).
		Update("revoked_at", &now).Error
}
