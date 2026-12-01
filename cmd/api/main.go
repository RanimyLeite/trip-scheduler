package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/RanimyLeite/trip-scheduler/internal/config"
	"github.com/RanimyLeite/trip-scheduler/internal/database"
	"github.com/RanimyLeite/trip-scheduler/internal/handler"
)

func main() {
	// Carrega as configurações
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Inicializa o pool do PostgreSQL
	dbPool, err := database.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbPool.Close()

	log.Println("PostgreSQL connection established")

	// Inicializa os handlers
	healthHandler := handler.NewHealthHandler(dbPool)

	// Inicializa o roteador
	router := chi.NewRouter()

	// Registra as rotas
	router.Get("/health", healthHandler.Live)
	router.Get("/health/ready", healthHandler.Ready)

	// Inicializa o servidor HTTP
	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server running on port %s", cfg.AppPort)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Error starting server: %v", err)
	}
}
