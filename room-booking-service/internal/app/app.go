package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"room-booking-service/internal/config"
	authinfra "room-booking-service/internal/infrastructure/auth"
	conferenceinfra "room-booking-service/internal/infrastructure/conference"
	database "room-booking-service/internal/infrastructure/db"
	"room-booking-service/internal/repository"
	"room-booking-service/internal/service"
	"room-booking-service/internal/transport/http/handlers"
	"room-booking-service/internal/transport/http/middleware"
	"room-booking-service/internal/transport/http/routes"

	"syscall"
)

type App struct {
	config *config.Config
}

func NewApp(cfg *config.Config) *App {
	app := &App{
		config: cfg,
	}
	return app
}

func (app *App) Run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logLevel := slog.LevelInfo
	if app.config.LogLevel != "" {
		switch app.config.LogLevel {
		case "ERROR", "error":
			logLevel = slog.LevelError
		case "INFO", "info":
			logLevel = slog.LevelInfo
		}
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))

	postgres, err := database.NewPostgresWithConfig(ctx, app.config.Postgres)
	if err != nil {
		return fmt.Errorf("failed to initialize postgres: %w", err)
	}
	defer postgres.Close()

	usersRepository := repository.NewUsersRepository(postgres.Pool)
	roomsRepository := repository.NewRoomsRepository(postgres.Pool)
	schedulesRepository := repository.NewSchedulesRepository(postgres.Pool)
	slotsRepository := repository.NewSlotsRepository(postgres.Pool)
	bookingsRepository := repository.NewBookingsRepository(postgres.Pool)
	txManager := database.NewTransactionManager(postgres.Pool)

	passwordHasher := authinfra.NewBcryptPasswordHasher(0)
	tokenIssuer := authinfra.NewJWTTokenIssuer(app.config.Auth.JWTSecret, app.config.Auth.JWTTTL)
	conferenceLinks := conferenceinfra.NewLinkProvider()

	authService := service.NewAuthService(usersRepository, passwordHasher, tokenIssuer)
	roomsService := service.NewRoomsService(roomsRepository)
	schedulesService := service.NewSchedulesService(schedulesRepository)
	slotsService := service.NewSlotsService(
		roomsRepository,
		schedulesRepository,
		slotsRepository,
	)
	bookingsService := service.NewBookingsService(slotsRepository, bookingsRepository, conferenceLinks, txManager)

	authHandler := handlers.NewAuthHandler(authService, logger)
	roomsHandler := handlers.NewRoomsHandler(roomsService, logger)
	schedulesHandler := handlers.NewSchedulesHandler(schedulesService, logger)
	slotsHandler := handlers.NewSlotsHandler(slotsService, logger)
	bookingsHandler := handlers.NewBookingsHandler(bookingsService, logger)

	recoverMw := middleware.RecoverMiddleware(logger)
	loggerMw := middleware.LoggingMiddleware(logger)
	authMw := middleware.AuthMiddleware(tokenIssuer)

	api := routes.SetupMainRouter(routes.Handlers{
		Auth:      authHandler,
		Rooms:     roomsHandler,
		Schedules: schedulesHandler,
		Slots:     slotsHandler,
		Bookings:  bookingsHandler,
	}, routes.RouteMiddlewares{
		Auth: authMw,
	}, recoverMw, loggerMw)

	serverAddr := fmt.Sprintf("%s:%d", app.config.Server.Host, app.config.Server.Port)
	srv := http.Server{
		Addr:    serverAddr,
		Handler: api,
	}

	serverErrCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrCh <- fmt.Errorf("server listen failed: %w", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	logger.Info("server started", "address", serverAddr)

	select {
	case err := <-serverErrCh:
		return err
	case <-quit:
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, app.config.Server.ShutdownTimeout)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown failed", "err", err)
		return err
	}
	return nil
}
