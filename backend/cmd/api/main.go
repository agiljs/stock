package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"stockflow/backend/internal/config"
	"stockflow/backend/internal/database"
	"stockflow/backend/internal/handler"
	"stockflow/backend/internal/repository"
	"stockflow/backend/internal/service"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Configuration error:", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}
	defer db.Close()

	log.Println("PostgreSQL connected successfully")

	productRepo := repository.NewProductRepository(db)
	stockRepo := repository.NewStockRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	productService := service.NewProductService(productRepo)

	stockService := service.NewStockService(
		stockRepo,
		productRepo,
	)

	orderService := service.NewOrderService(orderRepo)

	productHandler := handler.NewProductHandler(productService)
	stockHandler := handler.NewStockHandler(stockService)
	orderHandler := handler.NewOrderHandler(orderService)

	router := chi.NewRouter()

	// Health Check
	router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_, _ = w.Write([]byte(`{
					"status": "ok",
					"message": "StockFlow API is running"
				}`))
	})

	// Products
	router.Get("/api/products", productHandler.List)
	router.Post("/api/products", productHandler.Create)
	router.Put("/api/products/{id}", productHandler.Update)
	router.Delete("/api/products/{id}", productHandler.Delete)

	// Stock
	router.Post("/api/products/{id}/stock", stockHandler.Adjust)
	router.Get("/api/products/{id}/movements", stockHandler.ListMovements)

	// Orders
	router.Post("/api/orders", orderHandler.Create)
	router.Get("/api/orders/{id}", orderHandler.GetByID)
	router.Post("/api/orders/{id}/cancel", orderHandler.Cancel)

	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("StockFlow API running on port %s", cfg.AppPort)

		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Fatal("Server error:", err)
		}
	}()

	stop := make(chan os.Signal, 1)

	signal.Notify(
		stop,
		os.Interrupt,
		syscall.SIGTERM,
	)

	<-stop

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server shutdown error:", err)
	}

	log.Println("Server stopped successfully")
}
