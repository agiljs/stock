package service

import (
	"context"
	"errors"
	"fmt"

	"stockflow/backend/internal/model"
	"stockflow/backend/internal/repository"
)

type StockService struct {
	Repo        *repository.StockRepository
	ProductRepo *repository.ProductRepository
}

func NewStockService(
	repo *repository.StockRepository,
	productRepo *repository.ProductRepository,
) *StockService {
	return &StockService{
		Repo:        repo,
		ProductRepo: productRepo,
	}
}

func (s *StockService) AdjustStock(
	ctx context.Context,
	productID int,
	req model.AdjustStockRequest,
) (*model.Product, *model.StockMovement, error) {

	if productID <= 0 {
		return nil, nil, errors.New("invalid product ID")
	}

	if req.Type != "in" && req.Type != "out" {
		return nil, nil, errors.New("type must be in or out")
	}

	if req.Qty <= 0 {
		return nil, nil, errors.New("quantity must be greater than zero")
	}

	if req.Type == "in" {
		if err := s.ProductRepoCheck(ctx, productID); err != nil {
			return nil, nil, err
		}
	}

	return s.Repo.Adjust(ctx, productID, req)
}

func (s *StockService) ProductRepoCheck(
	ctx context.Context,
	productID int,
) error {

	_, err := s.ProductRepo.FindByID(ctx, productID)
	if err != nil {
		return err
	}

	return nil
}

func (s *StockService) GetMovements(
	ctx context.Context,
	productID int,
) ([]model.StockMovement, error) {

	if productID <= 0 {
		return nil, fmt.Errorf("invalid product ID")
	}

	_, err := s.ProductRepo.FindByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	return s.Repo.ListMovements(ctx, productID)
}
