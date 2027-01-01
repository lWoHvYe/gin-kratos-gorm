package inventory

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

// RunExpiry releases HELD reservations whose TTL elapsed. It is safe on every
// replica because Release uses a row lock and is idempotent.
func RunExpiry(ctx context.Context, db *sql.DB, svc *Service, logger *slog.Logger, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			expireOnce(ctx, db, svc, logger)
		}
	}
}

// expireOnce releases the HELD reservations whose TTL elapsed in one sweep. It
// carries warehouse_id through to Release so the exact reservation row is
// targeted; omitting it would default to W1 and could release an unexpired W1
// reservation while leaving the expired W2 reservation HELD.
func expireOnce(ctx context.Context, db *sql.DB, svc *Service, logger *slog.Logger) {
	rows, err := db.QueryContext(ctx, `SELECT order_no, sku_id, warehouse_id, quantity FROM stock_reservations
		WHERE status = 'HELD' AND expires_at <= NOW(3) ORDER BY expires_at LIMIT 100`)
	if err != nil {
		logger.Error("scan expired reservations", "error", err)
		return
	}
	defer func() { _ = rows.Close() }()
	type expired struct {
		orderNo     string
		skuID       int64
		warehouseID int64
		qty         int32
	}
	var list []expired
	for rows.Next() {
		var e expired
		if err := rows.Scan(&e.orderNo, &e.skuID, &e.warehouseID, &e.qty); err == nil {
			list = append(list, e)
		}
	}
	if err := rows.Err(); err != nil {
		logger.Error("iterate expired reservations", "error", err)
		return
	}
	for _, e := range list {
		if _, err := svc.Release(ctx, &pb.ReserveRequest{
			OrderNo: e.orderNo, SkuId: e.skuID, WarehouseId: e.warehouseID, Quantity: e.qty,
		}); err != nil {
			logger.Warn("release expired reservation", "order_no", e.orderNo, "sku_id", e.skuID,
				"warehouse_id", e.warehouseID, "error", err)
		}
	}
	if len(list) > 0 {
		logger.Info("expired reservation sweep", "released", len(list))
	}
}
