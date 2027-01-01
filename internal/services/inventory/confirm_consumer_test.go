package inventory

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"gin-kratos-gorm/internal/platform/consumer"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

type fakeConfirm struct {
	calls   int
	typ     string
	order   string
	items   []*pb.OrderItem
	summary operationSummary
}

func (f *fakeConfirm) applyInventoryOperation(_ context.Context, typ, orderNo string, items []*pb.OrderItem) (operationSummary, error) {
	f.calls++
	f.typ = typ
	f.order = orderNo
	f.items = items
	if f.summary.Status == "" {
		f.summary.Status = opStatusSucceeded
	}
	return f.summary, nil
}

func TestConfirmHandlerUsesOrderScope(t *testing.T) {
	f := &fakeConfirm{}
	if err := handleConfirmRequest(context.Background(), f, []byte(`{"order_no":"ORD-C","items":[{"sku_id":1,"warehouse_id":2,"quantity":2},{"sku_id":0,"quantity":1}]}`)); err != nil {
		t.Fatal(err)
	}
	if f.calls != 1 || f.typ != opTypeConfirm || f.order != "ORD-C" || len(f.items) != 1 ||
		f.items[0].GetQuantity() != 2 || f.items[0].GetWarehouseId() != 2 {
		t.Fatalf("calls=%d type=%s order=%s items=%+v", f.calls, f.typ, f.order, f.items)
	}
}

func TestConfirmHandlerRetriesPendingItems(t *testing.T) {
	f := &fakeConfirm{summary: operationSummary{Status: opStatusInProgress, Retryable: 1}}
	err := handleConfirmRequest(context.Background(), f,
		[]byte(`{"order_no":"ORD-PENDING","items":[{"sku_id":1,"warehouse_id":1,"quantity":1}]}`))
	if err == nil {
		t.Fatal("pending item must cause a retryable handler error")
	}
	if f.calls != 1 {
		t.Fatalf("calls = %d", f.calls)
	}
}

func TestConfirmHandlerAcksTerminalPartial(t *testing.T) {
	f := &fakeConfirm{summary: operationSummary{Status: opStatusPartial, Failed: 1}}
	err := handleConfirmRequest(context.Background(), f,
		[]byte(`{"order_no":"ORD-PARTIAL","items":[{"sku_id":1,"warehouse_id":1,"quantity":1}]}`))
	if err != nil {
		t.Fatalf("terminal PARTIAL must be Acked, got %v", err)
	}
}

// Legacy confirm payloads (no warehouse_id) are rejected permanently instead of
// silently retargeting the reservation to W1.
func TestConfirmHandlerRejectsLegacyPayloadWithoutWarehouse(t *testing.T) {
	f := &fakeConfirm{}
	err := handleConfirmRequest(context.Background(), f,
		[]byte(`{"order_no":"ORD-LEGACY","items":[{"sku_id":1,"quantity":1}]}`))
	if err == nil {
		t.Fatal("confirm payload without warehouse_id must be rejected")
	}
	if reflect.TypeOf(err) != reflect.TypeOf(consumer.Permanent(errors.New("sentinel"))) {
		t.Fatalf("legacy payload error must be permanent, got %T: %v", err, err)
	}
	if f.calls != 0 {
		t.Fatalf("rejected legacy payload reached applyInventoryOperation: calls=%d", f.calls)
	}
}

func TestConfirmHandlerRejectsMissingWarehouseAfterValidItem(t *testing.T) {
	f := &fakeConfirm{}
	err := handleConfirmRequest(context.Background(), f,
		[]byte(`{"order_no":"ORD-MIXED","items":[{"sku_id":1,"warehouse_id":1,"quantity":1},{"sku_id":2,"quantity":1}]}`))
	if err == nil || reflect.TypeOf(err) != reflect.TypeOf(consumer.Permanent(errors.New("sentinel"))) {
		t.Fatalf("missing warehouse in later item must be permanent, got %T: %v", err, err)
	}
	if f.calls != 0 {
		t.Fatalf("partially valid invalid payload reached applyInventoryOperation: calls=%d", f.calls)
	}
}
