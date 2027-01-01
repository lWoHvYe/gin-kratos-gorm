package main

import (
	"context"
	"os"
	"strings"
	"time"

	"gin-kratos-gorm/internal/platform/config"
	"gin-kratos-gorm/internal/platform/db"
	"gin-kratos-gorm/internal/platform/grpcx"
	"gin-kratos-gorm/internal/platform/log"
	"gin-kratos-gorm/internal/platform/mq"
	"gin-kratos-gorm/internal/platform/outbox"
	"gin-kratos-gorm/internal/platform/runtime"
	"gin-kratos-gorm/internal/platform/tracing"
	"gin-kratos-gorm/internal/services/cart"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// defaultCatalogAddr is the direct (non-discovery) catalog endpoint used when
// CATALOG_ADDR is unset.
const defaultCatalogAddr = "catalog:9002"

func main() {
	cfg, err := config.Load("cart")
	if err != nil {
		panic(err)
	}
	logger := log.New(cfg.Service, cfg.Env)
	shutdownTracing, err := tracing.Init(context.Background(), cfg.Service)
	if err != nil {
		logger.Error("init tracing", "error", err)
		os.Exit(1)
	}
	defer func() { _ = shutdownTracing(context.Background()) }()
	startupCtx, stopStartup := runtime.StartupContext()
	defer stopStartup()
	database, err := db.OpenWithPoolContext(startupCtx, cfg.MySQLDSN, cfg.MySQLMaxOpenConns, cfg.MySQLMaxIdleConns)
	if err != nil {
		logger.Error("open db", "error", err)
		os.Exit(1)
	}
	defer func() { _ = database.Close() }()
	client, err := mq.Connect(cfg.NATSURL)
	if err != nil {
		logger.Error("connect nats", "error", err)
		os.Exit(1)
	}
	defer client.Close()
	workers := runtime.NewWorkers()
	defer workers.Stop()
	workers.Go(func(ctx context.Context) { outbox.Relay(ctx, database, client, logger, time.Second) })
	// Cart talks to catalog directly by address; discovery is not used here.
	catalogAddr := envOr("CATALOG_ADDR", defaultCatalogAddr)
	catalogConn, err := grpcx.Dial(context.Background(), catalogAddr)
	if err != nil {
		logger.Error("dial catalog", "addr", catalogAddr, "error", err)
		os.Exit(1)
	}
	defer func() { _ = catalogConn.Close() }()
	gs := grpcx.NewServer(cfg, logger)
	svc := cart.New(database, pb.NewCatalogServiceClient(catalogConn), logger)
	pb.RegisterCartServiceServer(gs, svc)
	app := runtime.NewApp(cfg, logger, gs, runtime.HealthServer(cfg, database, logger, client.Healthy))
	if err := app.Run(); err != nil {
		logger.Error("run", "error", err)
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
