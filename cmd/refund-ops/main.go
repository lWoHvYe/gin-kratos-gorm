// Command refund-ops is the controlled operator entry for the refund review
// queue and the REARM/ABANDON durable commands (ADR-0015 §11). RELEASE is not
// wired yet; it lands with S4-2. It only calls the Order RefundOpsService; it
// never writes Order/AfterSales tables directly. The caller supplies a
// short-lived identity token via -token or REFUND_OPS_TOKEN.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	pb "gin-kratos-gorm/api/gen/mall/v1"
	"gin-kratos-gorm/internal/platform/grpcx"

	"google.golang.org/grpc"
)

type client interface {
	Queue(context.Context, *pb.RefundOpsQueueRequest, ...grpc.CallOption) (*pb.RefundOpsQueueReply, error)
	Request(context.Context, *pb.RefundOpsRequestAction, ...grpc.CallOption) (*pb.RefundOpsActionReply, error)
	Approve(context.Context, *pb.RefundOpsApproveRequest, ...grpc.CallOption) (*pb.RefundOpsActionReply, error)
	Review(context.Context, *pb.RefundOpsReviewRequest, ...grpc.CallOption) (*pb.RefundOpsActionReply, error)
	Claim(context.Context, *pb.RefundOpsClaimRequest, ...grpc.CallOption) (*pb.RefundOpsActionReply, error)
	Execute(context.Context, *pb.RefundOpsExecuteRequest, ...grpc.CallOption) (*pb.RefundOpsActionReply, error)
	Retry(context.Context, *pb.RefundOpsRetryRequest, ...grpc.CallOption) (*pb.RefundOpsActionReply, error)
}

func main() {
	addr := flag.String("addr", env("ORDER_ADDR", "order:9006"), "Order gRPC address")
	token := flag.String("token", env("REFUND_OPS_TOKEN", ""), "short-lived refund-ops identity token")
	timeout := flag.Duration("timeout", 30*time.Second, "overall timeout")
	flag.Parse()
	*token = strings.TrimSpace(*token)
	if *token == "" {
		fatal("-token (or REFUND_OPS_TOKEN) is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	conn, err := grpcx.Dial(ctx, *addr)
	if err != nil {
		fatal("dial order: " + err.Error())
	}
	defer func() { _ = conn.Close() }()
	if err := run(ctx, *token, flag.Args(), pb.NewRefundOpsServiceClient(conn), os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "refund-ops failed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, token string, args []string, c client, out *os.File) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: refund-ops -token <token> <queue|claim|request|approve|review|execute|retry> [flags]")
	}
	switch args[0] {
	case "queue":
		fs := flag.NewFlagSet("queue", flag.ContinueOnError)
		limit := fs.Int("limit", 100, "max items")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		reply, err := c.Queue(ctx, &pb.RefundOpsQueueRequest{Token: token, Limit: int32(*limit)})
		if err != nil {
			return err
		}
		return writeJSON(out, reply)
	case "claim":
		fs := flag.NewFlagSet("claim", flag.ContinueOnError)
		refundID := fs.String("refund-id", "", "refund_id")
		ticket := fs.String("ticket", "", "RVW ticket")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		reply, err := c.Claim(ctx, &pb.RefundOpsClaimRequest{Token: token, RefundId: *refundID, Ticket: *ticket})
		if err != nil {
			return err
		}
		return writeJSON(out, reply)
	case "request":
		fs := flag.NewFlagSet("request", flag.ContinueOnError)
		authorizationID := fs.String("authorization-id", "", "authorization id")
		opID := fs.String("op-id", "", "operation id (idempotency key)")
		action := fs.String("action", "", "REARM|ABANDON (RELEASE arrives with S4-2)")
		refundID := fs.String("refund-id", "", "refund_id")
		orderNo := fs.String("order-no", "", "order_no")
		groupNo := fs.String("group-no", "", "group_no")
		afterSaleNo := fs.String("after-sale-no", "", "ordinary after_sale_no (== refund_id)")
		batchID := fs.String("batch-id", "", "TCC/legacy batch_id")
		amount := fs.Int64("amount-cent", 0, "amount")
		reason := fs.String("reason-code", "", "D-24 reason code")
		evidence := fs.String("evidence-ref", "", "evidence reference")
		ticket := fs.String("ticket", "", "RVW ticket")
		ownerApproval := fs.String("owner-approval-ref", "", "ABANDON owner approval")
		expires := fs.String("expires-at", "", "RFC3339 authorization expiry")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.EqualFold(strings.TrimSpace(*action), "RELEASE") {
			return fmt.Errorf("RELEASE is not available until S4-2; use the legacy refund-commitment-release path")
		}
		reply, err := c.Request(ctx, &pb.RefundOpsRequestAction{
			Token: token, AuthorizationId: *authorizationID, OpId: *opID, Action: *action,
			RefundId: *refundID, OrderNo: *orderNo, GroupNo: *groupNo, AfterSaleNo: *afterSaleNo,
			BatchId: *batchID, AmountCent: *amount, ReasonCode: *reason, EvidenceRef: *evidence,
			Ticket: *ticket, OwnerApprovalRef: *ownerApproval, ExpiresAt: *expires,
		})
		if err != nil {
			return err
		}
		return writeJSON(out, reply)
	case "approve", "review":
		fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
		authorizationID := fs.String("authorization-id", "", "authorization id")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if args[0] == "approve" {
			reply, err := c.Approve(ctx, &pb.RefundOpsApproveRequest{Token: token, AuthorizationId: *authorizationID})
			if err != nil {
				return err
			}
			return writeJSON(out, reply)
		}
		reply, err := c.Review(ctx, &pb.RefundOpsReviewRequest{Token: token, AuthorizationId: *authorizationID})
		if err != nil {
			return err
		}
		return writeJSON(out, reply)
	case "execute", "retry":
		fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
		authorizationID := fs.String("authorization-id", "", "authorization id")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if args[0] == "execute" {
			reply, err := c.Execute(ctx, &pb.RefundOpsExecuteRequest{Token: token, AuthorizationId: *authorizationID})
			if err != nil {
				return err
			}
			return writeJSON(out, reply)
		}
		reply, err := c.Retry(ctx, &pb.RefundOpsRetryRequest{Token: token, AuthorizationId: *authorizationID})
		if err != nil {
			return err
		}
		return writeJSON(out, reply)
	default:
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

func writeJSON(out *os.File, value any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func fatal(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(2)
}
