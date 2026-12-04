#!/bin/sh
# REFUND-IMPLEMENT-01 AC-F22: Payment direct-refund calls are only allowed in
# the legacy fallback files (all gated by REFUND_ORCHESTRATOR_ENABLED). Any new
# file calling Refund/RefundOrder/RefundBatch fails this scan.
set -eu
allowed="
internal/services/aftersales/workers.go
internal/services/aftersales/responsibility.go
internal/services/order/tcc_payment.go
internal/services/order/legacy_resolution.go
internal/services/order/legacy_resolution_worker.go
internal/services/payment/service.go
internal/services/payment/refund_batch.go
internal/services/payment/consumer.go
internal/services/payment/settlement.go
internal/services/payment/tcc.go
internal/services/admin/orders_handlers.go
"
fail=0
hits=$(grep -RInE '\.(Refund|RefundOrder|RefundBatch)\(' internal/services \
  --include='*.go' | grep -v '_test.go' || true)
echo "$hits" | while IFS= read -r hit; do
  [ -n "$hit" ] || continue
  file=${hit%%:*}
  if ! echo "$allowed" | grep -qxF "$file"; then
    echo "unexpected Payment direct-refund call: $hit"
    fail=1
  fi
done

exit "$fail"
