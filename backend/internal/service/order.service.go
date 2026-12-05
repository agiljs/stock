package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"stockflow/backend/internal/model"
	"stockflow/backend/internal/repository"
)

type OrderService struct {
	Repo *repository.OrderRepository
}

func NewOrderService(repo *repository.OrderRepository) *OrderService {
	return &OrderService{
		Repo: repo,
	}
}

func (s *OrderService) Create(
	ctx context.Context,
	req model.CreateOrderRequest,
) (*model.Order, error) {

	req.Customer = strings.TrimSpace(req.Customer)

	if req.Customer == "" {
		return nil, fmt.Errorf(
			"%w: customer name is required",
			ErrValidation,
		)
	}

	if len(req.Items) == 0 {
		return nil, fmt.Errorf(
			"%w: order must contain at least one item",
			ErrValidation,
		)
	}

	seen := make(map[string]bool)

	for i := range req.Items {
		req.Items[i].SKU = strings.TrimSpace(req.Items[i].SKU)

		if req.Items[i].SKU == "" {
			return nil, fmt.Errorf(
				"%w: SKU is required for every item",
				ErrValidation,
			)
		}

		if req.Items[i].Qty <= 0 {
			return nil, fmt.Errorf(
				"%w: quantity for SKU %s must be greater than zero",
				ErrValidation,
				req.Items[i].SKU,
			)
		}

		if seen[req.Items[i].SKU] {
			return nil, fmt.Errorf(
				"%w: duplicate SKU %s is not allowed",
				ErrValidation,
				req.Items[i].SKU,
			)
		}

		seen[req.Items[i].SKU] = true
	}

	return s.Repo.Create(ctx, req)
}

func (s *OrderService) GetByID(
	ctx context.Context,
	id int,
) (*model.Order, error) {

	if id <= 0 {
		return nil, fmt.Errorf(
			"%w: invalid order ID",
			ErrValidation,
		)
	}

	return s.Repo.GetByID(ctx, id)
}

func (s *OrderService) Cancel(
	ctx context.Context,
	id int,
) (*model.Order, error) {

	if id <= 0 {
		return nil, fmt.Errorf(
			"%w: invalid order ID",
			ErrValidation,
		)
	}

	return s.Repo.Cancel(ctx, id)
}

var _ = errors.Is
