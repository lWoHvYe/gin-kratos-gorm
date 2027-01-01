package gateway

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"gin-kratos-gorm/internal/platform/apperr"
	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"

	"google.golang.org/grpc"
)

type fakeReceiptDisputeFulfillment struct {
	pb.FulfillmentServiceClient
	shipment *pb.Shipment
	getErr   error
	openErr  error
	openReq  *pb.OpenReceiptDisputeRequest
}

func (f *fakeReceiptDisputeFulfillment) GetShipment(_ context.Context, _ *pb.GetShipmentRequest, _ ...grpc.CallOption) (*pb.Shipment, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.shipment, nil
}

func (f *fakeReceiptDisputeFulfillment) OpenReceiptDispute(_ context.Context, req *pb.OpenReceiptDisputeRequest, _ ...grpc.CallOption) (*pb.ReceiptDispute, error) {
	f.openReq = req
	if f.openErr != nil {
		return nil, f.openErr
	}
	return &pb.ReceiptDispute{Id: 1, ShipmentNo: req.GetShipmentNo(), Status: "OPEN"}, nil
}

func newReceiptDisputeHandlers(fulfillment pb.FulfillmentServiceClient) *handlers {
	return &handlers{
		clients: &Clients{
			Order:       &fakeShortageOrder{order: &pb.Order{OrderNo: "ORD-1", UserId: 9}},
			Fulfillment: fulfillment,
		},
		log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

func TestOpenReceiptDisputeOwnershipAndWindow(t *testing.T) {
	cases := []struct {
		name       string
		shipment   *pb.Shipment
		openErr    error
		body       []byte
		wantStatus int
		wantUser   int64
	}{
		{
			name:       "success",
			shipment:   &pb.Shipment{ShipmentNo: "SHP-1", OrderNo: "ORD-1"},
			body:       []byte(`{"shipment_no":"SHP-1","reason":"not received"}`),
			wantStatus: 200,
			wantUser:   9,
		},
		{
			name:       "same user other order shipment",
			shipment:   &pb.Shipment{ShipmentNo: "SHP-2", OrderNo: "ORD-2"},
			body:       []byte(`{"shipment_no":"SHP-2","reason":"not received"}`),
			wantStatus: 403,
		},
		{
			name:       "missing shipment",
			shipment:   &pb.Shipment{ShipmentNo: "SHP-1", OrderNo: "ORD-1"},
			body:       []byte(`{"reason":"not received"}`),
			wantStatus: 400,
		},
		{
			name:       "outside window",
			shipment:   &pb.Shipment{ShipmentNo: "SHP-1", OrderNo: "ORD-1"},
			openErr:    apperr.Failed("the dispute window has passed"),
			body:       []byte(`{"shipment_no":"SHP-1","reason":"not received"}`),
			wantStatus: 422,
		},
		{
			name:       "no delivery evidence",
			shipment:   &pb.Shipment{ShipmentNo: "SHP-1", OrderNo: "ORD-1"},
			openErr:    apperr.Failed("shipment has no delivery evidence"),
			body:       []byte(`{"shipment_no":"SHP-1","reason":"not received"}`),
			wantStatus: 422,
		},
		{
			name:       "duplicate open is idempotent",
			shipment:   &pb.Shipment{ShipmentNo: "SHP-1", OrderNo: "ORD-1"},
			body:       []byte(`{"shipment_no":"SHP-1","reason":"not received"}`),
			wantStatus: 200,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeReceiptDisputeFulfillment{shipment: tc.shipment, openErr: tc.openErr}
			h := newReceiptDisputeHandlers(f)
			c, w := shortageContext("POST", "/api/v1/orders/ORD-1/receipt-disputes", tc.body)
			h.openReceiptDispute(c)
			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, tc.wantStatus, w.Body.String())
			}
			if tc.wantUser != 0 && (f.openReq == nil || f.openReq.GetUserId() != tc.wantUser) {
				t.Fatalf("open request = %+v", f.openReq)
			}
		})
	}
}
