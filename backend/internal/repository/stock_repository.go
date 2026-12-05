package repository

import (
	"context"
	"fmt"

	"stockflow/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StockRepository struct {
	DB *pgxpool.Pool
}

func NewStockRepository(db *pgxpool.Pool) *StockRepository {
	return &StockRepository{DB: db}
}

func (r *StockRepository) Adjust(
	ctx context.Context,
	productID int,
	req model.AdjustStockRequest,
) (*model.Product, *model.StockMovement, error) {

	tx, err := r.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, nil, fmt.Errorf("begin stock transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var product model.Product

	if req.Type == "in" {
		err = tx.QueryRow(ctx, `
			UPDATE products
			SET stock = stock + $2
			WHERE id = $1
			RETURNING id, sku, name, price, stock,
				is_active, created_at
		`, productID, req.Qty).Scan(
			&product.ID,
			&product.SKU,
			&product.Name,
			&product.Price,
			&product.Stock,
			&product.IsActive,
			&product.CreatedAt,
		)
	} else {
		err = tx.QueryRow(ctx, `
			UPDATE products
			SET stock = stock - $2
			WHERE id = $1 AND stock >= $2
			RETURNING id, sku, name, price, stock,
				is_active, created_at
		`, productID, req.Qty).Scan(
			&product.ID,
			&product.SKU,
			&product.Name,
			&product.Price,
			&product.Stock,
			&product.IsActive,
			&product.CreatedAt,
		)
	}

	if err == pgx.ErrNoRows {
		var exists bool

		err = tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM products WHERE id = $1
			)
		`, productID).Scan(&exists)

		if err != nil {
			return nil, nil, fmt.Errorf("check product: %w", err)
		}

		if !exists {
			return nil, nil, ErrProductNotFound
		}

		var available int

		err = tx.QueryRow(ctx, `
			SELECT stock FROM products WHERE id = $1
		`, productID).Scan(&available)

		if err != nil {
			return nil, nil, fmt.Errorf("get available stock: %w", err)
		}

		return nil, nil, &InsufficientStockError{
			Available: available,
		}
	}

	if err != nil {
		return nil, nil, fmt.Errorf("update product stock: %w", err)
	}

	var movement model.StockMovement

	err = tx.QueryRow(ctx, `
		INSERT INTO stock_movements (
			product_id, type, qty, note
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, product_id, type, qty, note, created_at
	`, productID, req.Type, req.Qty, req.Note).Scan(
		&movement.ID,
		&movement.ProductID,
		&movement.Type,
		&movement.Qty,
		&movement.Note,
		&movement.CreatedAt,
	)

	if err != nil {
		return nil, nil, fmt.Errorf("create stock movement: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf("commit stock transaction: %w", err)
	}

	return &product, &movement, nil
}

func (r *StockRepository) ListMovements(
	ctx context.Context,
	productID int,
) ([]model.StockMovement, error) {

	rows, err := r.DB.Query(ctx, `
		SELECT
			id,
			product_id,
			type,
			qty,
			note,
			created_at
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY created_at DESC, id DESC
	`, productID)

	if err != nil {
		return nil, fmt.Errorf("list movements: %w", err)
	}
	defer rows.Close()

	movements := make([]model.StockMovement, 0)

	for rows.Next() {
		var movement model.StockMovement

		err := rows.Scan(
			&movement.ID,
			&movement.ProductID,
			&movement.Type,
			&movement.Qty,
			&movement.Note,
			&movement.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan movement: %w", err)
		}

		movements = append(movements, movement)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate movements: %w", err)
	}

	return movements, nil
}

type InsufficientStockError struct {
	Available int
}

func (e *InsufficientStockError) Error() string {
	return "insufficient stock"
}
