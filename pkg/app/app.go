package app

import (
	"context"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/TaylorChen/forge/pkg/config"
	"github.com/TaylorChen/forge/pkg/dbx"
	"github.com/TaylorChen/forge/pkg/di"
	"github.com/TaylorChen/forge/pkg/healthz"
	"github.com/TaylorChen/forge/pkg/httpx"
	"github.com/TaylorChen/forge/pkg/logx"
	"github.com/TaylorChen/forge/pkg/metrics"
	"github.com/TaylorChen/forge/pkg/redisx"
	"github.com/TaylorChen/forge/pkg/registry"
	consulreg "github.com/TaylorChen/forge/pkg/registry/consul"
	"github.com/TaylorChen/forge/pkg/swagger"
	"github.com/TaylorChen/forge/pkg/telemetry"
)

type Application struct {
	Cfg       *config.AppConfig
	DI        *di.Container
	Server    *httpx.Server
	Registry  registry.ServiceRegistrar
	shutdowns []func(context.Context) error
}

func New(cfg *config.AppConfig) (*Application, error) {
	if err := logx.Init(cfg.Env); err != nil {
		return nil, err
	}

	container := di.New()

	server := httpx.FromConfig(cfg)
	// base middlewares
	r := server.Router()
	r.Use(httpx.RequestID(), httpx.AccessLog(), httpx.RecoveryJSON(), httpx.CORSMiddleware(), httpx.ErrorWrapper())

	app := &Application{
		Cfg:       cfg,
		DI:        container,
		Server:    server,
		Registry:  registry.NoopRegistry{},
		shutdowns: make([]func(context.Context) error, 0, 2),
	}

	// Telemetry
	if cfg.Telemetry.Enabled {
		if sd, err := telemetry.Init(context.Background(), cfg); err == nil {
			app.shutdowns = append(app.shutdowns, sd)
		}
	}

	// Swagger (optional)
	if cfg.Swagger.Enabled {
		switch cfg.Swagger.Provider {
		case "swaggo":
			// placeholder route
			r.GET("/swagger", func(c *httpx.Context) {
				c.JSON(http.StatusOK, map[string]string{"hint": "enable http-swagger in your app and call swagger.MountSwaggo"})
			})
		default:
			swagger.MountFile(r, cfg.Swagger.Doc)
		}
	}

	// Built-in routes
	if cfg.Metrics.Enabled {
		metrics.MountRouter(r, cfg.Metrics.Path)
	}
	healthz.MountRouter(r)

	// DB
	db, err := dbx.Open(dbx.Options{Driver: cfg.Database.Driver, DSN: cfg.Database.DSN})
	if err != nil {
		return nil, err
	}
	if db != nil {
		container.Register("gorm", db)
	}

	// Redis
	redisClient := redisx.NewClient(redisx.Options{Addr: cfg.Redis.Addr, Password: cfg.Redis.Password, DB: cfg.Redis.DB})
	container.Register("redis", redisClient)

	// registry wiring
	if cfg.Registry.Type == "consul" {
		if r, err := consulreg.New(cfg.Registry.Address); err == nil {
			app.Registry = r
		}
	}
	return app, nil
}

// Run starts the HTTP server and handles graceful shutdown.
func (a *Application) Run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// service register
	_ = a.Registry.Register(ctx, a.Cfg.AppName, a.Cfg.HTTP.Addr, map[string]string{"env": a.Cfg.Env})
	defer a.Registry.Deregister(context.Background(), a.Cfg.AppName, a.Cfg.HTTP.Addr)

	go func() { _ = a.Server.Start() }()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for i := len(a.shutdowns) - 1; i >= 0; i-- {
		_ = a.shutdowns[i](shutdownCtx)
	}
	return a.Server.Shutdown(shutdownCtx)
}
