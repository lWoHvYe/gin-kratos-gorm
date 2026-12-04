#!/bin/sh
# REFUND-IMPLEMENT-01 AC-F22: Payment direct-refund calls are only allowed in
# the legacy fallback files (all gated by REFUND_ORCHESTRATOR_ENABLED). Any new
# file calling Refund/RefundOrder/RefundBatch fails this scan.
set -eu
root=${REFUND_WRITERS_ROOT:-internal/services}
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
hits=$(grep -RInE '\.(Refund|RefundOrder|RefundBatch)\(' "$root" \
  --include='*.go' | grep -v '_test.go' || true)
tmp=$(mktemp)
printf '%s\n' "$hits" > "$tmp"
bad=0
while IFS= read -r hit; do
  [ -n "$hit" ] || continue
  file=${hit%%:*}
  if ! printf '%s\n' "$allowed" | grep -qxF "$file"; then
    echo "unexpected Payment direct-refund call: $hit"
    bad=1
  fi
done < "$tmp"
rm -f "$tmp"
exit "$bad"
