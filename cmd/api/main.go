package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpadapter "upi-payment-system/internal/adapters/inbound/http"
	emailadapter "upi-payment-system/internal/adapters/outbound/email"
	"upi-payment-system/internal/adapters/outbound/postgres"
	"upi-payment-system/internal/adapters/outbound/security"
	"upi-payment-system/internal/application"
	"upi-payment-system/internal/infrastructure/config"
	"upi-payment-system/internal/infrastructure/database"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Load environment configuration.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	// Connect to PostgreSQL.
	dbPool, err := database.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer dbPool.Close()

	log.Println("PostgreSQL connected successfully")

	// Create outbound repositories.
	userRepo := postgres.NewUserPostgresRepository(dbPool)
	accountRepo := postgres.NewAccountPostgresRepository(dbPool)
	transactionRepo := postgres.NewTransactionPostgresRepository(dbPool)
	ledgerRepo := postgres.NewLedgerPostgresRepository(dbPool)
	passwordResetRepo := postgres.NewPasswordResetPostgresRepository(dbPool)

	registrationOTPRepo := postgres.NewRegistrationOTPPostgresRepository(dbPool)

	// Create security and email adapters.
	passwordHasher := security.NewBcryptPasswordHasher()

	emailSender := emailadapter.NewSMTPSender(
		cfg.SMTPHost,
		cfg.SMTPPort,
		cfg.SMTPUsername,
		cfg.SMTPPassword,
		cfg.SMTPFrom,
	)

	// Create payment processor.
	paymentProcessor := postgres.NewPaymentPostgresProcessor(dbPool)

	// Create application services.
	userService := application.NewUserService(
		userRepo,
		passwordHasher,
		cfg.JWTSecret,
		cfg.JWTExpiryHours,
	)

	accountService := application.NewAccountService(accountRepo)

	paymentService := application.NewPaymentService(
		accountRepo,
		transactionRepo,
		paymentProcessor,
	)

	passwordResetService := application.NewPasswordResetService(
		userRepo,
		passwordResetRepo,
		passwordHasher,
		emailSender,
	)

	registrationService := application.NewRegistrationService(
		registrationOTPRepo,
		userRepo,
		passwordHasher,
		emailSender,
	)
	// Keep the ledger repository available for future use.
	_ = ledgerRepo

	// Create Echo server.
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
			"Idempotency-Key",
		},
	}))

	// Create HTTP handlers.
	authHandler := httpadapter.NewAuthHandler(userService)
	registrationHandler := httpadapter.NewRegistrationHandler(
		registrationService,
	)
	passwordResetHandler := httpadapter.NewPasswordResetHandler(passwordResetService)
	accountHandler := httpadapter.NewAccountHandler(accountService)
	userProfileHandler := httpadapter.NewUserProfileHandler(userService)
	paymentHandler := httpadapter.NewPaymentHandler(paymentService)

	// Register API routes.
	httpadapter.RegisterRoutes(
		e,
		authHandler,
		registrationHandler,
		passwordResetHandler,
		accountHandler,
		userProfileHandler,
		paymentHandler,
		cfg.JWTSecret,
	)
	// Health check.
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "UP",
			"app":    "Just Pay",
		})
	})

	// Start HTTP server.
	go func() {
		log.Println("Starting Just Pay backend on port 8080")

		if err := e.Start(":8080"); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Printf("Server error: %v", err)
		}
	}()

	// Wait for shutdown signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutdown signal received")

	// Graceful shutdown.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	log.Println("HTTP server stopped")
	log.Println("Closing PostgreSQL connection pool")
}
