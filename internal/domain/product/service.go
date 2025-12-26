package product

import "context"

type Service interface {
	Create(ctx context.Context, name string, price int) (*Product, error)
	GetByID(ctx context.Context, id uint) (*Product, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, name string, price int) (*Product, error) {
	newProduct := &Product{
		Name:  name,
		Price: price,
	}
	if err := s.repo.Create(ctx, newProduct); err != nil {
		return nil, err
	}
	return newProduct, nil
}

func (s *service) GetByID(ctx context.Context, id uint) (*Product, error) {
	return s.repo.GetByID(ctx, id)
}
