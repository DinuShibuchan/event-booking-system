package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"event-booking-system/internal/config"
	"event-booking-system/internal/database"
	"event-booking-system/internal/handler"
	"event-booking-system/internal/repository"
	"event-booking-system/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client, err := database.NewPostgresClient(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database initialization failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := client.Close(); closeErr != nil {
			slog.Error("failed to close database client", "error", closeErr)
		}
	}()

	if err := database.Migrate(ctx, client); err != nil {
		slog.Error("database migration failed", "error", err)
		os.Exit(1)
	}

	venueRepo := repository.NewEntVenueRepository(client)
	eventRepo := repository.NewEntEventRepository(client)
	attendeeRepo := repository.NewEntAttendeeRepository(client)
	bookingRepo := repository.NewEntBookingRepository(client)

	venueSvc := service.NewVenueService(venueRepo)
	eventSvc := service.NewEventService(eventRepo, venueRepo)
	attendeeSvc := service.NewAttendeeService(attendeeRepo)
	bookingSvc := service.NewBookingService(bookingRepo, eventRepo, attendeeRepo)

	venueHandler := handler.NewVenueHandler(venueSvc)
	eventHandler := handler.NewEventHandler(eventSvc, bookingSvc)
	attendeeHandler := handler.NewAttendeeHandler(attendeeSvc, bookingSvc)
	bookingHandler := handler.NewBookingHandler(bookingSvc)

	router := handler.NewRouter(venueHandler, eventHandler, attendeeHandler, bookingHandler)

	slog.Info("starting event booking API server", "port", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		slog.Error("server terminated with error", "error", err)
		os.Exit(1)
	}
}
