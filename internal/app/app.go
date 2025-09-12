package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/misshanya/m-bank/internal/config"
	"github.com/misshanya/m-bank/internal/db/ent"
	tokenrepo "github.com/misshanya/m-bank/internal/repository/tokens"
	userrepo "github.com/misshanya/m-bank/internal/repository/users"
	tokenservice "github.com/misshanya/m-bank/internal/service/tokens"
	transactionservice "github.com/misshanya/m-bank/internal/service/transactions"
	userservice "github.com/misshanya/m-bank/internal/service/users"
	"github.com/misshanya/m-bank/internal/transport/http/middleware/auth"
	transactionhandler "github.com/misshanya/m-bank/internal/transport/http/v1/transactions"
	userhandler "github.com/misshanya/m-bank/internal/transport/http/v1/users"
	"github.com/misshanya/m-bank/internal/uow"
	"github.com/misshanya/m-bank/pkg/crypto"
	"github.com/valkey-io/valkey-go"
)

type App struct {
	cfg          *config.Config
	l            *slog.Logger
	e            *echo.Echo
	valkeyClient valkey.Client
	entClient    *ent.Client
}

// New creates and initializes a new instance of App
func New(ctx context.Context, cfg *config.Config, l *slog.Logger) (*App, error) {
	a := &App{
		cfg: cfg,
		l:   l,
	}

	if err := a.initDB(); err != nil {
		return nil, err
	}

	if err := a.migrateDB(ctx); err != nil {
		return nil, err
	}

	if err := a.initValkey(); err != nil {
		return nil, err
	}

	a.initEcho()

	hasher := crypto.NewHasher(a.cfg.Hasher.Cost)

	tokenRepo := tokenrepo.NewTokenRepo(a.valkeyClient)
	userRepo := userrepo.NewUserRepo(a.entClient)

	uowProvider := uow.NewEntUnitOfWorkProvider(a.entClient)

	tokenService := tokenservice.NewTokenService(
		l,
		tokenRepo,
		tokenservice.Params{
			AccessTTL:  a.cfg.Tokens.AccessTTL,
			RefreshTTL: a.cfg.Tokens.RefreshTTL,
			Size:       a.cfg.Tokens.Size,
		},
	)
	userService := userservice.NewUserService(
		l,
		userRepo,
		hasher,
		tokenService,
	)
	transactionService := transactionservice.NewTransactionService(
		l,
		userRepo,
		uowProvider,
	)

	authMiddleware := auth.NewMiddleware(tokenService)

	userHandler := userhandler.NewUserHandler(userService, authMiddleware)
	transactionHandler := transactionhandler.NewTransactionHandler(transactionService, authMiddleware)

	apiGroup := a.e.Group("/api/v1")
	userGroup := apiGroup.Group("/user")
	transactionGroup := apiGroup.Group("/transaction")

	userHandler.Setup(userGroup)
	transactionHandler.Setup(transactionGroup)

	return a, nil
}

// Start performs a start of all functional services
func (a *App) Start(errChan chan<- error) {
	a.l.Info("Starting...")
	if err := a.e.Start(a.cfg.HttpSrv.Addr); err != nil {
		errChan <- err
	}
}

// Stop performs a graceful shutdown for all components
func (a *App) Stop(ctx context.Context) error {
	a.l.Info("[!] Shutting down...")

	var stopErr error

	a.l.Info("Closing database client...")
	if err := a.entClient.Close(); err != nil {
		stopErr = errors.Join(stopErr, fmt.Errorf("failed to close ent client: %w", err))
	}

	a.l.Info("Closing Valkey connection...")
	a.valkeyClient.Close()

	a.l.Info("Stopping http server...")
	if err := a.e.Shutdown(ctx); err != nil {
		stopErr = errors.Join(stopErr, fmt.Errorf("failed to shutdown http server: %w", err))
	}

	if stopErr != nil {
		return stopErr
	}

	a.l.Info("Stopped gracefully")
	return nil
}

// initDB sets up PostgreSQL db
func (a *App) initDB() error {
	db, err := sql.Open("pgx", a.cfg.Postgres.URL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	drv := entsql.OpenDB(dialect.Postgres, db)
	a.entClient = ent.NewClient(ent.Driver(drv))

	return nil
}

// migrateDB performs a migration to ensure the schema is up to date
func (a *App) migrateDB(ctx context.Context) error {
	return a.entClient.Schema.Create(ctx)
}

// initValkey sets up a connection to cache
func (a *App) initValkey() error {
	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: []string{a.cfg.Valkey.Addr},
		Password:    a.cfg.Valkey.Password,
	})
	if err != nil {
		return fmt.Errorf("failed to init Valkey connection: %w", err)
	}
	a.valkeyClient = client
	return nil
}

// initEcho sets up a new Echo instance with logger
func (a *App) initEcho() {
	a.e = echo.New()
	a.e.HideBanner = true
	a.e.HidePort = true
	a.e.Pre(middleware.RemoveTrailingSlash())
	a.e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogError:    true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if v.Error == nil {
				a.l.LogAttrs(context.Background(), slog.LevelInfo, "REQUEST",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.String("ip", v.RemoteIP),
					slog.String("latency", time.Now().Sub(v.StartTime).String()),
				)
			} else {
				a.l.LogAttrs(context.Background(), slog.LevelError, "REQUEST_ERROR",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.String("ip", v.RemoteIP),
					slog.String("latency", time.Now().Sub(v.StartTime).String()),
					slog.String("err", v.Error.Error()),
				)
			}
			return nil
		},
	}))
}
