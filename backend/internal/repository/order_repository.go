package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"

	"stockflow/backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrOrderNotFound  = errors.New("order not found")
	ErrOrderCancelled = errors.New("order already cancelled")
)

type OrderSKUNotFoundError struct {
	SKU string
}

func (e *OrderSKUNotFoundError) Error() string {
	return "SKU not found: " + e.SKU
}

type OrderInsufficientStockError struct {
	SKU       string
	Available int
}

func (e *OrderInsufficientStockError) Error() string {
	return "insufficient stock for SKU: " + e.SKU
}

type OrderRepository struct {
	DB *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) Create(
	ctx context.Context,
	req model.CreateOrderRequest,
) (*model.Order, error) {

	tx, err := r.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin order transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	skus := make([]string, 0, len(req.Items))

	for _, item := range req.Items {
		skus = append(skus, item.SKU)
	}

	sort.Strings(skus)

	rows, err := tx.Query(ctx, `
		SELECT id, sku, name, price, stock, is_active
		FROM products
		WHERE sku = ANY($1::text[])
		ORDER BY sku
		FOR UPDATE
	`, skus)

	if err != nil {
		return nil, fmt.Errorf("lock order products: %w", err)
	}

	type lockedProduct struct {
		ID       int
		SKU      string
		Name     string
		Price    int64
		Stock    int
		IsActive bool
	}

	products := make(map[string]lockedProduct)

	for rows.Next() {
		var p lockedProduct

		if err := rows.Scan(
			&p.ID,
			&p.SKU,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.IsActive,
		); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan locked product: %w", err)
		}

		products[p.SKU] = p
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate locked products: %w", err)
	}

	rows.Close()

	for _, item := range req.Items {
		product, exists := products[item.SKU]

		if !exists {
			return nil, &OrderSKUNotFoundError{
				SKU: item.SKU,
			}
		}

		if !product.IsActive {
			return nil, fmt.Errorf(
				"product SKU %s is inactive",
				item.SKU,
			)
		}

		if product.Stock < item.Qty {
			return nil, &OrderInsufficientStockError{
				SKU:       item.SKU,
				Available: product.Stock,
			}
		}
	}

	var total int64

	for _, item := range req.Items {
		product := products[item.SKU]
		subtotal := product.Price * int64(item.Qty)

		if subtotal > math.MaxInt32-total {
			return nil, errors.New("order total exceeds maximum allowed value")
		}

		total += subtotal
	}

	var order model.Order

	err = tx.QueryRow(ctx, `
		INSERT INTO sales_orders (
			customer,
			status,
			total
		)
		VALUES ($1, 'CREATED', $2)
		RETURNING id, customer, status, total, created_at
	`, req.Customer, total).Scan(
		&order.ID,
		&order.Customer,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create sales order: %w", err)
	}

	order.Items = make([]model.OrderItem, 0, len(req.Items))

	for _, item := range req.Items {
		product := products[item.SKU]

		var remainingStock int

		err = tx.QueryRow(ctx, `
			UPDATE products
			SET stock = stock - $2
			WHERE id = $1
			  AND stock >= $2
			  AND is_active = TRUE
			RETURNING stock
		`, product.ID, item.Qty).Scan(&remainingStock)

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &OrderInsufficientStockError{
				SKU:       item.SKU,
				Available: product.Stock,
			}
		}

		if err != nil {
			return nil, fmt.Errorf("decrement stock: %w", err)
		}

		var orderItem model.OrderItem

		err = tx.QueryRow(ctx, `
			INSERT INTO sales_order_items (
				order_id,
				sku,
				qty,
				unit_price
			)
			VALUES ($1, $2, $3, $4)
			RETURNING id, order_id, sku, qty, unit_price
		`, order.ID, item.SKU, item.Qty, product.Price).Scan(
			&orderItem.ID,
			&orderItem.OrderID,
			&orderItem.SKU,
			&orderItem.Qty,
			&orderItem.UnitPrice,
		)

		if err != nil {
			return nil, fmt.Errorf("create order item: %w", err)
		}

		note := fmt.Sprintf("Sales order #%d", order.ID)

		_, err = tx.Exec(ctx, `
			INSERT INTO stock_movements (
				product_id,
				type,
				qty,
				note
			)
			VALUES ($1, 'out', $2, $3)
		`, product.ID, item.Qty, note)

		if err != nil {
			return nil, fmt.Errorf("create order stock movement: %w", err)
		}

		order.Items = append(order.Items, orderItem)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit order transaction: %w", err)
	}

	return &order, nil
}

func (r *OrderRepository) GetByID(
	ctx context.Context,
	id int,
) (*model.Order, error) {

	var order model.Order

	err := r.DB.QueryRow(ctx, `
		SELECT
			id,
			customer,
			status,
			total,
			created_at,
			cancelled_at
		FROM sales_orders
		WHERE id = $1
	`, id).Scan(
		&order.ID,
		&order.Customer,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
		&order.CancelledAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrOrderNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get order: %w", err)
	}

	order.Items = make([]model.OrderItem, 0)

	rows, err := r.DB.Query(ctx, `
		SELECT id, order_id, sku, qty, unit_price
		FROM sales_order_items
		WHERE order_id = $1
		ORDER BY id
	`, id)

	if err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item model.OrderItem

		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.SKU,
			&item.Qty,
			&item.UnitPrice,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}

		order.Items = append(order.Items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}

	return &order, nil
}

func (r *OrderRepository) Cancel(
	ctx context.Context,
	id int,
) (*model.Order, error) {

	tx, err := r.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin cancellation transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var order model.Order

	err = tx.QueryRow(ctx, `
		SELECT id, customer, status, total, created_at, cancelled_at
		FROM sales_orders
		WHERE id = $1
		FOR UPDATE
	`, id).Scan(
		&order.ID,
		&order.Customer,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
		&order.CancelledAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrOrderNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("lock order: %w", err)
	}

	if order.Status == "CANCELLED" {
		return nil, ErrOrderCancelled
	}

	rows, err := tx.Query(ctx, `
		SELECT id, order_id, sku, qty, unit_price
		FROM sales_order_items
		WHERE order_id = $1
		ORDER BY sku
	`, id)

	if err != nil {
		return nil, fmt.Errorf("get cancellation items: %w", err)
	}

	order.Items = make([]model.OrderItem, 0)

	for rows.Next() {
		var item model.OrderItem

		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.SKU,
			&item.Qty,
			&item.UnitPrice,
		); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan cancellation item: %w", err)
		}

		order.Items = append(order.Items, item)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate cancellation items: %w", err)
	}

	rows.Close()

	skus := make([]string, 0, len(order.Items))

	for _, item := range order.Items {
		skus = append(skus, item.SKU)
	}

	sort.Strings(skus)

	productRows, err := tx.Query(ctx, `
		SELECT id, sku
		FROM products
		WHERE sku = ANY($1::text[])
		ORDER BY sku
		FOR UPDATE
	`, skus)

	if err != nil {
		return nil, fmt.Errorf("lock cancellation products: %w", err)
	}

	productIDs := make(map[string]int)

	for productRows.Next() {
		var productID int
		var sku string

		if err := productRows.Scan(&productID, &sku); err != nil {
			productRows.Close()
			return nil, fmt.Errorf("scan cancellation product: %w", err)
		}

		productIDs[sku] = productID
	}

	if err := productRows.Err(); err != nil {
		productRows.Close()
		return nil, fmt.Errorf("iterate cancellation products: %w", err)
	}

	productRows.Close()

	if len(productIDs) != len(skus) {
		return nil, errors.New("one or more order products no longer exist")
	}

	for _, item := range order.Items {
		productID := productIDs[item.SKU]

		_, err := tx.Exec(ctx, `
			UPDATE products
			SET stock = stock + $2
			WHERE id = $1
		`, productID, item.Qty)

		if err != nil {
			return nil, fmt.Errorf("restore product stock: %w", err)
		}

		note := fmt.Sprintf("Cancelled sales order #%d", order.ID)

		_, err = tx.Exec(ctx, `
			INSERT INTO stock_movements (
				product_id,
				type,
				qty,
				note
			)
			VALUES ($1, 'in', $2, $3)
		`, productID, item.Qty, note)

		if err != nil {
			return nil, fmt.Errorf("create cancellation movement: %w", err)
		}
	}

	err = tx.QueryRow(ctx, `
		UPDATE sales_orders
		SET status = 'CANCELLED',
			cancelled_at = now()
		WHERE id = $1
		RETURNING cancelled_at
	`, id).Scan(&order.CancelledAt)

	if err != nil {
		return nil, fmt.Errorf("update order status: %w", err)
	}

	order.Status = "CANCELLED"

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit cancellation: %w", err)
	}

	return &order, nil
}

var _ *pgconn.PgError
