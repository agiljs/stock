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


	productService := service.NewProductService(productRepo)

	stockService := service.NewStockService(
		stockRepo,
		productRepo,
	)

	productHandler := handler.NewProductHandler(productService)
	stockHandler := handler.NewStockHandler(stockService)


	router := chi.NewRouter()

	router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_, _ = w.Write([]byte(`{
			"status": "ok",
			"message": "StockFlow API is running"
		}`))
	})

	// router.Route("/api", func(r chi.Router) {
		router.Get("/products", productHandler.List)
		router.Post("/products", productHandler.Create)

		// r.Route("/products/{id}", func(r chi.Router) {
			router.Put("/", productHandler.Update)
			router.Delete("/", productHandler.Delete)

			router.Post("/stock", stockHandler.Adjust)
			router.Get("/movements", stockHandler.ListMovements)
		// })
	// })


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
