package main

import (
	"context"
	"os"
	"time"

	"gin-kratos-gorm/internal/platform/config"
	"gin-kratos-gorm/internal/platform/db"
	"gin-kratos-gorm/internal/platform/grpcx"
	"gin-kratos-gorm/internal/platform/log"
	"gin-kratos-gorm/internal/platform/mq"
	"gin-kratos-gorm/internal/platform/outbox"
	"gin-kratos-gorm/internal/platform/runtime"
	"gin-kratos-gorm/internal/platform/tracing"
	"gin-kratos-gorm/internal/services/pricing"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func main() {
	cfg, err := config.Load("pricing")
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

	catalogAddr := os.Getenv("CATALOG_ADDR")
	if catalogAddr == "" {
		catalogAddr = "catalog:9002"
	}
	conn, err := grpcx.Dial(context.Background(), catalogAddr)
	if err != nil {
		logger.Error("dial catalog", "addr", catalogAddr, "error", err)
		os.Exit(1)
	}
	defer func() { _ = conn.Close() }()
	catalog := pb.NewCatalogServiceClient(conn)

	gs := grpcx.NewServer(cfg, logger)
	svc := pricing.New(database, catalog, logger)
	workers.Go(func(ctx context.Context) { pricing.RunOrderCancelledConsumer(ctx, client, svc, logger) })
	workers.Go(func(ctx context.Context) { pricing.RunOrderPaidConsumer(ctx, client, svc, logger) })
	workers.Go(func(ctx context.Context) { pricing.RunPromotionExpiry(ctx, svc, logger, time.Minute) })
	workers.Go(func(ctx context.Context) { pricing.RunCouponLockSweeper(ctx, database, logger, time.Minute) })
	workers.Go(func(ctx context.Context) { pricing.RunQuoteCleanup(ctx, database, logger, time.Hour) })
	pb.RegisterPricingServiceServer(gs, svc)
	pb.RegisterPromotionServiceServer(gs, svc.Promotion())
	app := runtime.NewApp(cfg, logger, gs, runtime.HealthServer(cfg, database, logger, client.Healthy))
	if err := app.Run(); err != nil {
		logger.Error("run", "error", err)
		os.Exit(1)
	}
}
