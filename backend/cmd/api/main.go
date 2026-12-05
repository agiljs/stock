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
)

func main() {
	// Load environment variables dari file .env.
	// Jika file tidak ditemukan, aplikasi tetap mencoba
	// membaca environment variables dari sistem.
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment")
	}

	// Load konfigurasi aplikasi.
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Configuration error:", err)
	}

	// Connect ke PostgreSQL.
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}
	defer db.Close()

	log.Println("PostgreSQL connected successfully")

	// Membuat HTTP router.
	router := chi.NewRouter()

	// Health check endpoint.
	router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_, _ = w.Write([]byte(`{
			"status": "ok",
			"message": "StockFlow API is running"
		}`))
	})

	// Membuat HTTP server.
	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Menjalankan server di goroutine.
	go func() {
		log.Printf("StockFlow API running on port %s", cfg.AppPort)

		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Fatal("Server error:", err)
		}
	}()

	// Menunggu sinyal penghentian aplikasi.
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
