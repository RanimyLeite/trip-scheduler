package main

import (
	"log"
	"net/http"
	"time"
	_ "time/tzdata"

	"github.com/go-chi/chi/v5"

	"github.com/RanimyLeite/trip-scheduler/internal/config"
	"github.com/RanimyLeite/trip-scheduler/internal/database"
	"github.com/RanimyLeite/trip-scheduler/internal/handler"
	"github.com/RanimyLeite/trip-scheduler/internal/repository"
	"github.com/RanimyLeite/trip-scheduler/internal/service"
)

func main() {
	// Configurações
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Banco de dados
	dbPool, err := database.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbPool.Close()

	log.Println("PostgreSQL connection established")

	// Repositories
	tripRepository := repository.NewTripRepository(dbPool)
	allocationRepository := repository.NewAllocationRepository(dbPool)
	cancellationRepository := repository.NewCancellationRepository(dbPool)
	dailyScheduleRepository := repository.NewDailyScheduleRepository(dbPool)

	// Services
	syncService := service.NewSyncService(
		tripRepository,
		cfg.DriverMinRest,
	)

	cancellationService := service.NewCancellationService(
		cancellationRepository,
	)

	allocationService := service.NewAllocationService(
		allocationRepository,
		cfg.DriverMinRest,
	)

	dailyScheduleService := service.NewDailyScheduleService(
		dailyScheduleRepository,
	)

	txtExporter := service.NewTXTExporter()

	exportService := service.NewExportService(
		dailyScheduleRepository,
		txtExporter,
	)

	// Handlers
	healthHandler := handler.NewHealthHandler(dbPool, cfg.DBHealthTimeout)
	syncHandler := handler.NewSyncHandler(syncService)

	tripHandler := handler.NewTripHandler(
		allocationService,
		cancellationService,
	)

	garageHandler := handler.NewGarageHandler(
		dailyScheduleService,
		exportService,
	)

	// Router
	router := chi.NewRouter()

	router.Get("/health", healthHandler.Live)
	router.Get("/health/ready", healthHandler.Ready)

	router.Post("/sync/trips", syncHandler.SyncTrips)

	router.Post("/trips/{id}/allocate", tripHandler.Allocate)
	router.Post("/trips/{id}/cancel", tripHandler.Cancel)

	router.Get(
		"/garages/{code}/daily-schedule",
		garageHandler.GetDailySchedule,
	)

	router.Get(
		"/garages/{code}/export",
		garageHandler.ExportSchedule,
	)

	// HTTP Server
	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server running on port %s", cfg.AppPort)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Error starting server: %v", err)
	}
}
