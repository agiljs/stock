package repository

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"

	"stockflow/backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupOrderTestDB(t *testing.T) (*pgxpool.Pool, *OrderRepository) {
	t.Helper()

	databaseURL := os.Getenv("STOCKFLOW_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("STOCKFLOW_TEST_DATABASE_URL belum diatur")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("gagal membuat koneksi database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	var databaseName string
	err = pool.QueryRow(ctx, "SELECT current_database()").Scan(&databaseName)
	if err != nil {
		t.Fatalf("gagal membaca nama database: %v", err)
	}

	if databaseName != "stockflow_test" {
		t.Fatalf(
			"test hanya boleh berjalan pada database stockflow_test, database saat ini: %s",
			databaseName,
		)
	}

	_, err = pool.Exec(ctx, `
		TRUNCATE TABLE
			stock_movements,
			sales_order_items,
			sales_orders,
			products
		RESTART IDENTITY CASCADE
	`)
	if err != nil {
		t.Fatalf("gagal membersihkan database test: %v", err)
	}

	return pool, NewOrderRepository(pool)
}

func insertTestProduct(
	t *testing.T,
	pool *pgxpool.Pool,
	sku string,
	name string,
	price int,
	stock int,
) int {
	t.Helper()

	ctx := context.Background()

	var productID int

	err := pool.QueryRow(ctx, `
		INSERT INTO products (sku, name, price, stock, is_active)
		VALUES ($1, $2, $3, $4, TRUE)
		RETURNING id
	`, sku, name, price, stock).Scan(&productID)

	if err != nil {
		t.Fatalf("gagal membuat produk %s: %v", sku, err)
	}

	return productID
}

func countRows(
	t *testing.T,
	pool *pgxpool.Pool,
	tableName string,
) int {
	t.Helper()

	var count int

	query := "SELECT COUNT(*) FROM " + tableName

	err := pool.QueryRow(context.Background(), query).Scan(&count)
	if err != nil {
		t.Fatalf("gagal menghitung data tabel %s: %v", tableName, err)
	}

	return count
}

// TEST 1:
// Jika salah satu produk stoknya tidak cukup,
// seluruh order harus gagal tanpa mengubah database.
func TestCreateOrder_InsufficientStock(t *testing.T) {
	ctx := context.Background()

	pool, repo := setupOrderTestDB(t)

	insertTestProduct(
		t,
		pool,
		"TEST-001",
		"Laptop Test",
		1000000,
		10,
	)

	insertTestProduct(
		t,
		pool,
		"TEST-002",
		"Mouse Test",
		200000,
		1,
	)

	request := model.CreateOrderRequest{
		Customer: "Customer Test",
		Items: []model.CreateOrderItemRequest{
			{SKU: "TEST-001", Qty: 2},
			{SKU: "TEST-002", Qty: 2},
		},
	}

	_, err := repo.Create(ctx, request)

	if err == nil {
		t.Fatal("seharusnya order gagal karena stok TEST-002 tidak cukup")
	}

	var stockErr *OrderInsufficientStockError

	if !errors.As(err, &stockErr) {
		t.Fatalf(
			"seharusnya OrderInsufficientStockError, tetapi mendapatkan: %v",
			err,
		)
	}

	if stockErr.SKU != "TEST-002" {
		t.Errorf(
			"SKU error tidak sesuai: ingin TEST-002, mendapatkan %s",
			stockErr.SKU,
		)
	}

	if stockErr.Available != 1 {
		t.Errorf(
			"available tidak sesuai: ingin 1, mendapatkan %d",
			stockErr.Available,
		)
	}

	var stock1 int
	var stock2 int

	err = pool.QueryRow(ctx,
		"SELECT stock FROM products WHERE sku = $1",
		"TEST-001",
	).Scan(&stock1)
	if err != nil {
		t.Fatal(err)
	}

	err = pool.QueryRow(ctx,
		"SELECT stock FROM products WHERE sku = $1",
		"TEST-002",
	).Scan(&stock2)
	if err != nil {
		t.Fatal(err)
	}

	if stock1 != 10 {
		t.Errorf("stok TEST-001 berubah: ingin 10, mendapatkan %d", stock1)
	}

	if stock2 != 1 {
		t.Errorf("stok TEST-002 berubah: ingin 1, mendapatkan %d", stock2)
	}

	if count := countRows(t, pool, "sales_orders"); count != 0 {
		t.Errorf("seharusnya tidak ada order, mendapatkan %d", count)
	}

	if count := countRows(t, pool, "sales_order_items"); count != 0 {
		t.Errorf("seharusnya tidak ada order item, mendapatkan %d", count)
	}

	if count := countRows(t, pool, "stock_movements"); count != 0 {
		t.Errorf("seharusnya tidak ada stock movement, mendapatkan %d", count)
	}
}

// TEST 2:
// Order berhasil dibuat, stok berkurang,
// dan stock movement tercatat.
func TestCreateOrder_HappyPath(t *testing.T) {
	ctx := context.Background()

	pool, repo := setupOrderTestDB(t)

	productID1 := insertTestProduct(
		t,
		pool,
		"TEST-003",
		"Laptop Test",
		1000000,
		10,
	)

	productID2 := insertTestProduct(
		t,
		pool,
		"TEST-004",
		"Mouse Test",
		200000,
		5,
	)

	request := model.CreateOrderRequest{
		Customer: "Customer Test",
		Items: []model.CreateOrderItemRequest{
			{SKU: "TEST-003", Qty: 2},
			{SKU: "TEST-004", Qty: 3},
		},
	}

	order, err := repo.Create(ctx, request)

	if err != nil {
		t.Fatalf("order seharusnya berhasil dibuat: %v", err)
	}

	if order.Total != 2600000 {
		t.Errorf(
			"total tidak sesuai: ingin 2600000, mendapatkan %d",
			order.Total,
		)
	}

	if order.Status != "CREATED" {
		t.Errorf(
			"status tidak sesuai: ingin CREATED, mendapatkan %s",
			order.Status,
		)
	}

	var stock1 int
	var stock2 int

	err = pool.QueryRow(ctx,
		"SELECT stock FROM products WHERE id = $1",
		productID1,
	).Scan(&stock1)
	if err != nil {
		t.Fatal(err)
	}

	err = pool.QueryRow(ctx,
		"SELECT stock FROM products WHERE id = $1",
		productID2,
	).Scan(&stock2)
	if err != nil {
		t.Fatal(err)
	}

	if stock1 != 8 {
		t.Errorf("stok TEST-003 seharusnya 8, mendapatkan %d", stock1)
	}

	if stock2 != 2 {
		t.Errorf("stok TEST-004 seharusnya 2, mendapatkan %d", stock2)
	}

	if count := countRows(t, pool, "sales_orders"); count != 1 {
		t.Errorf("seharusnya ada 1 order, mendapatkan %d", count)
	}

	if count := countRows(t, pool, "sales_order_items"); count != 2 {
		t.Errorf("seharusnya ada 2 order item, mendapatkan %d", count)
	}

	var movementCount int

	err = pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM stock_movements
		WHERE type = 'out'
	`).Scan(&movementCount)
	if err != nil {
		t.Fatal(err)
	}

	if movementCount != 2 {
		t.Errorf(
			"seharusnya ada 2 movement OUT, mendapatkan %d",
			movementCount,
		)
	}

	var movementQty1 int
	var movementQty2 int

	err = pool.QueryRow(ctx, `
		SELECT qty
		FROM stock_movements
		WHERE product_id = $1 AND type = 'out'
	`, productID1).Scan(&movementQty1)
	if err != nil {
		t.Fatal(err)
	}

	err = pool.QueryRow(ctx, `
		SELECT qty
		FROM stock_movements
		WHERE product_id = $1 AND type = 'out'
	`, productID2).Scan(&movementQty2)
	if err != nil {
		t.Fatal(err)
	}

	if movementQty1 != 2 {
		t.Errorf("movement TEST-003 seharusnya 2, mendapatkan %d", movementQty1)
	}

	if movementQty2 != 3 {
		t.Errorf("movement TEST-004 seharusnya 3, mendapatkan %d", movementQty2)
	}
}

func TestCreateOrder_ConcurrentOrders(t *testing.T) {
	ctx := context.Background()

	pool, repo := setupOrderTestDB(t)

	// Stok awal hanya 10 unit.
	insertTestProduct(
		t,
		pool,
		"TEST-005",
		"Laptop Concurrency Test",
		1000000,
		10,
	)

	// Dua order akan mencoba membeli 7 unit secara bersamaan.
	const numberOfOrders = 2

	start := make(chan struct{})
	results := make(chan error, numberOfOrders)

	var wg sync.WaitGroup

	for i := 0; i < numberOfOrders; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			// Menunggu sampai kedua goroutine siap.
			<-start

			request := model.CreateOrderRequest{
				Customer: "Concurrent Customer",
				Items: []model.CreateOrderItemRequest{
					{
						SKU: "TEST-005",
						Qty: 7,
					},
				},
			}

			_, err := repo.Create(ctx, request)
			results <- err
		}()
	}

	// Memulai kedua order hampir bersamaan.
	close(start)

	wg.Wait()
	close(results)

	successCount := 0
	insufficientStockCount := 0

	for err := range results {
		if err == nil {
			successCount++
			continue
		}

		var stockErr *OrderInsufficientStockError

		if errors.As(err, &stockErr) {
			insufficientStockCount++

			if stockErr.SKU != "TEST-005" {
				t.Errorf("SKU error tidak sesuai: %s", stockErr.SKU)
			}

			continue
		}

		t.Errorf("mendapatkan error yang tidak diharapkan: %v", err)
	}

	// Hanya satu order boleh berhasil.
	if successCount != 1 {
		t.Errorf(
			"seharusnya hanya 1 order berhasil, mendapatkan %d",
			successCount,
		)
	}

	// Satu order lainnya harus ditolak karena stok tidak cukup.
	if insufficientStockCount != 1 {
		t.Errorf(
			"seharusnya 1 order ditolak karena stok, mendapatkan %d",
			insufficientStockCount,
		)
	}

	// Pastikan stok tidak pernah menjadi negatif.
	var finalStock int

	err := pool.QueryRow(ctx, `
		SELECT stock
		FROM products
		WHERE sku = $1
	`, "TEST-005").Scan(&finalStock)

	if err != nil {
		t.Fatal(err)
	}

	if finalStock != 3 {
		t.Errorf(
			"stok akhir seharusnya 3, mendapatkan %d",
			finalStock,
		)
	}

	// Hanya satu order yang boleh tersimpan.
	if count := countRows(t, pool, "sales_orders"); count != 1 {
		t.Errorf(
			"seharusnya hanya 1 order tersimpan, mendapatkan %d",
			count,
		)
	}

	if count := countRows(t, pool, "sales_order_items"); count != 1 {
		t.Errorf(
			"seharusnya hanya 1 order item tersimpan, mendapatkan %d",
			count,
		)
	}

	// Hanya satu movement OUT sebanyak 7 unit.
	var movementCount int
	var movementQty int

	err = pool.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(qty), 0)
		FROM stock_movements
		WHERE type = 'out'
	`).Scan(&movementCount, &movementQty)

	if err != nil {
		t.Fatal(err)
	}

	if movementCount != 1 {
		t.Errorf(
			"seharusnya ada 1 movement OUT, mendapatkan %d",
			movementCount,
		)
	}

	if movementQty != 7 {
		t.Errorf(
			"total movement OUT seharusnya 7, mendapatkan %d",
			movementQty,
		)
	}
}
