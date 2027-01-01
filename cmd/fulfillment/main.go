package main

import (
	"context"
	"errors"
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
	"gin-kratos-gorm/internal/services/fulfillment"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func main() {
	cfg, err := config.Load("fulfillment")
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
	// R0.4b: validate the settlement switch before any worker/consumer is
	// registered. Failure is fatal and must never fall back to paid. Exit code
	// 3 is the stable "approval-row gate rejected" contract (Addendum §2.1.4);
	// the log always carries mode/approval_id/reason (plus the human detail).
	approval, err := fulfillment.VerifySettlementSwitch(startupCtx, database, fulfillment.SettlementSwitchConfig{
		Mode:         cfg.FulfillmentSettleConsumerMode,
		ApprovalID:   cfg.SettleReleaseApprovalID,
		ReleaseRange: cfg.SettleReleaseRange,
	})
	if err != nil {
		var switchErr *fulfillment.SettlementSwitchError
		if errors.As(err, &switchErr) {
			logger.Error("settlement switch verification failed",
				"mode", switchErr.Mode, "approval_id", switchErr.ApprovalID,
				"reason", switchErr.Reason, "detail", switchErr.Detail, "error", switchErr)
		} else {
			logger.Error("settlement switch verification failed",
				"mode", cfg.FulfillmentSettleConsumerMode,
				"approval_id", cfg.SettleReleaseApprovalID,
				"reason", fulfillment.ReasonApprovalDBUnavailable, "error", err)
		}
		os.Exit(3)
	}
	logger.Info("settlement switch verified",
		"mode", cfg.FulfillmentSettleConsumerMode,
		"approval_id", approval.ApprovalID,
		"release_range", approval.ReleaseRange)
	if cfg.FulfillmentSettleConsumerMode == config.FulfillmentSettleConsumerShadow {
		// T4.4 (dual-consume, record/compare only) is not delivered yet. Running
		// the paid consumer here would create shipments in shadow mode, so the
		// only fail-closed choice is to refuse startup. This rejection happens
		// after the approval gate (gate reason wins) and exits 4.
		logger.Error("shadow settlement consumer is not implemented (T4.4); refusing to start instead of falling back to the paid path",
			"mode", cfg.FulfillmentSettleConsumerMode,
			"approval_id", approval.ApprovalID,
			"reason", fulfillment.ReasonShadowNotDelivered,
			"error", &fulfillment.SettlementSwitchError{
				Mode:       cfg.FulfillmentSettleConsumerMode,
				ApprovalID: approval.ApprovalID,
				Reason:     fulfillment.ReasonShadowNotDelivered,
				Detail:     "observe-only dual consumer not delivered; do not delete this guard before the T4.4 exit conditions",
			})
		os.Exit(4)
	}
	client, err := mq.Connect(cfg.NATSURL)
	if err != nil {
		logger.Error("connect nats", "error", err)
		os.Exit(1)
	}
	defer client.Close()
	workers := runtime.NewWorkers()
	defer workers.Stop()
	workers.Go(func(ctx context.Context) { outbox.Relay(ctx, database, client, logger, time.Second) })
	orderAddr := os.Getenv("ORDER_ADDR")
	if orderAddr == "" {
		orderAddr = "order:9006"
	}
	orderConn, err := grpcx.Dial(context.Background(), orderAddr)
	if err != nil {
		logger.Error("dial order", "error", err)
		os.Exit(1)
	}
	defer func() { _ = orderConn.Close() }()
	gs := grpcx.NewServer(cfg, logger)
	svc := fulfillment.NewWithOptions(database, client, logger, pb.NewOrderServiceClient(orderConn), fulfillment.Options{
		CarrierRegistryEnabled:     cfg.CarrierRegistryEnabled,
		DeliveryAutoConfirmEnabled: cfg.DeliveryAutoConfirmEnabled,
	})
	switch cfg.FulfillmentSettleConsumerMode {
	case config.FulfillmentSettleConsumerSettled:
		workers.Go(func(ctx context.Context) { fulfillment.RunOrderSettledConsumer(ctx, client, svc, logger) })
	default:
		workers.Go(func(ctx context.Context) { fulfillment.RunOrderPaidConsumer(ctx, client, svc, logger) })
	}
	workers.Go(func(ctx context.Context) { fulfillment.RunAfterSaleRefundConsumer(ctx, client, svc, logger) })
	workers.Go(func(ctx context.Context) { fulfillment.RunRefundAdmittedConsumer(ctx, client, svc, logger) })
	workers.Go(func(ctx context.Context) {
		fulfillment.RunDeliveryAutoConfirmWorker(ctx, svc, logger, 15*time.Second)
	})
	workers.Go(func(ctx context.Context) {
		fulfillment.RunReceiptDisputeSLAWorker(ctx, database, logger, time.Minute)
	})
	pb.RegisterFulfillmentServiceServer(gs, svc)
	app := runtime.NewApp(cfg, logger, gs, runtime.HealthServer(cfg, database, logger, client.Healthy))
	if err := app.Run(); err != nil {
		logger.Error("run", "error", err)
		os.Exit(1)
	}
}
