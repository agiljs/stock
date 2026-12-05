package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"stockflow/backend/internal/model"
	"stockflow/backend/internal/repository"
)

// var ErrValidation = errors.New("validation error")

type ProductService struct {
	Repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{Repo: repo}
}

func (s *ProductService) List(
	ctx context.Context,
	search string,
	page int,
	limit int,
) (*model.ProductListResult, error) {

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	products, total, err := s.Repo.List(
		ctx,
		strings.TrimSpace(search),
		page,
		limit,
	)

	if err != nil {
		return nil, err
	}

	return &model.ProductListResult{
		Data:  products,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

func (s *ProductService) GetByID(
	ctx context.Context,
	id int,
) (*model.Product, error) {
	if id <= 0 {
		return nil, errors.New("invalid product ID")
	}

	return s.Repo.FindByID(ctx, id)
}

func (s *ProductService) Create(
	ctx context.Context,
	req model.CreateProductRequest,
) (*model.Product, error) {

	req.SKU = strings.TrimSpace(req.SKU)
	req.Name = strings.TrimSpace(req.Name)

	if req.SKU == "" {
		return nil, fmt.Errorf("%w: SKU is required", ErrValidation)
	}

	if req.Name == "" {
		return nil, errors.New("product name is required")
	}

	if req.Price < 0 {
		return nil, errors.New("price cannot be negative")
	}

	return s.Repo.Create(ctx, req)
}

func (s *ProductService) Update(
	ctx context.Context,
	id int,
	req model.UpdateProductRequest,
) (*model.Product, error) {

	if id <= 0 {
		return nil, errors.New("invalid product ID")
	}

	req.SKU = strings.TrimSpace(req.SKU)
	req.Name = strings.TrimSpace(req.Name)

	if req.SKU == "" {
		return nil, fmt.Errorf("%w: SKU is required", ErrValidation)
	}

	if req.Name == "" {
		return nil, fmt.Errorf("%w: product name is required", ErrValidation)
	}

	if req.Price < 0 {
		return nil, fmt.Errorf("%w: price cannot be negative", ErrValidation)
	}

	return s.Repo.Update(ctx, id, req)
}

func (s *ProductService) Delete(
	ctx context.Context,
	id int,
) error {

	if id <= 0 {
		return fmt.Errorf("invalid product ID")
	}

	return s.Repo.Delete(ctx, id)
}
