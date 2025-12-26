package dto

import "go-gin-boilerplate/internal/domain/product"

type CreateProductRequest struct {
	Name  string `json:"name" binding:"required"`
	Price int    `json:"price" binding:"required"`
}

type ProductResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

func ProductResponseFromModel(model *product.Product) ProductResponse {
	return ProductResponse{
		ID:    model.ID,
		Name:  model.Name,
		Price: model.Price,
	}
}
