package repository

import (
	"context"
	"errors"
	"fmt"

	"stockflow/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrProductHasHistory = errors.New("product has history")
	ErrDuplicateSKU      = errors.New("sku already exists")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type ProductRepository struct {
	DB *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{DB: db}
}

func (r *ProductRepository) List(
	ctx context.Context,
	search string,
	page int,
	limit int,
) ([]model.Product, int, error) {

	offset := (page - 1) * limit

	var total int

	err := r.DB.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM products
		WHERE sku ILIKE $1 OR name ILIKE $1
	`, "%"+search+"%").Scan(&total)

	if err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	rows, err := r.DB.Query(ctx, `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active,
			p.created_at,
			MAX(sm.created_at) AS last_movement_at
		FROM products p
		LEFT JOIN stock_movements sm
			ON sm.product_id = p.id
		WHERE p.sku ILIKE $1 OR p.name ILIKE $1
		GROUP BY p.id
		ORDER BY p.id DESC
		LIMIT $2 OFFSET $3
	`, "%"+search+"%", limit, offset)

	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]model.Product, 0)

	for rows.Next() {
		var p model.Product

		err := rows.Scan(
			&p.ID,
			&p.SKU,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.IsActive,
			&p.CreatedAt,
			&p.LastMovementAt,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}

		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate products: %w", err)
	}

	return products, total, nil
}

func (r *ProductRepository) FindByID(
	ctx context.Context,
	id int,
) (*model.Product, error) {

	var p model.Product

	err := r.DB.QueryRow(ctx, `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active,
			p.created_at,
			MAX(sm.created_at)
		FROM products p
		LEFT JOIN stock_movements sm
			ON sm.product_id = p.id
		WHERE p.id = $1
		GROUP BY p.id
	`, id).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
		&p.LastMovementAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrProductNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}

	return &p, nil
}

func (r *ProductRepository) Create(
	ctx context.Context,
	req model.CreateProductRequest,
) (*model.Product, error) {

	var p model.Product

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	err := r.DB.QueryRow(ctx, `
		INSERT INTO products (
			sku, name, price, is_active
		)
		VALUES ($1, $2, $3, $4)
		RETURNING
			id, sku, name, price, stock,
			is_active, created_at
	`, req.SKU, req.Name, req.Price, isActive).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateSKU
		}

		return nil, fmt.Errorf("create product: %w", err)
	}

	return &p, nil
}

func (r *ProductRepository) Update(
    ctx context.Context,
    id int,
    req model.UpdateProductRequest,
) (*model.Product, error) {

    var p model.Product

    isActive := true
    if req.IsActive != nil {
        isActive = *req.IsActive
    }

    err := r.DB.QueryRow(ctx, `
        UPDATE products
        SET
            name = $2,
            price = $3,
            is_active = $4
        WHERE id = $1
        RETURNING
            id, sku, name, price, stock,
            is_active, created_at
    `, id, req.Name, req.Price, isActive).Scan(
        &p.ID,
        &p.SKU,
        &p.Name,
        &p.Price,
        &p.Stock,
        &p.IsActive,
        &p.CreatedAt,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return nil, ErrProductNotFound
    }

    if err != nil {
        return nil, fmt.Errorf("update product: %w", err)
    }

    return &p, nil
}

func (r *ProductRepository) Delete(
	ctx context.Context,
	id int,
) error {

	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin delete transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var productID int

	err = tx.QueryRow(ctx, `
		SELECT id
		FROM products
		WHERE id = $1
		FOR UPDATE
	`, id).Scan(&productID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrProductNotFound
	}
	if err != nil {
		return fmt.Errorf("lock product: %w", err)
	}

	var hasHistory bool

	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM stock_movements
			WHERE product_id = $1

			UNION ALL

			SELECT 1
			FROM sales_order_items
			WHERE sku = (
				SELECT sku FROM products WHERE id = $1
			)
		)
	`, id).Scan(&hasHistory)

	if err != nil {
		return fmt.Errorf("check product history: %w", err)
	}

	if hasHistory {
		return ErrProductHasHistory
	}

	_, err = tx.Exec(ctx, `
		DELETE FROM products WHERE id = $1
	`, id)

	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	return tx.Commit(ctx)
}
