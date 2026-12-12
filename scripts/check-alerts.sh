#!/bin/sh
# Structural guard for the after-sale backlog alerts, plus a best-effort
# promtool firing test for the rules covered by alerts_test.yml. With
# REQUIRE_PROMTOOL=1 (CI), promtool is mandatory and the script fails instead
# of silently falling back to structural-only.
set -eu
root="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
file="$root/deploy/compose/observability/alerts.yml"

ruby - "$file" <<'RUBY'
require "yaml"
path = ARGV.fetch(0)
rules = YAML.load_file(path).fetch("groups").flat_map { |g| g.fetch("rules") }
required = {
  "MallReconciliationDiffs" => ["max by (service, equation) (mall_reconciliation_diffs_total) > 0", "10m", "warning"],
  "MallAfterSaleRestockBacklog" => ["mall_aftersale_restock_backlog > 0", "10m", "warning"],
  "MallAfterSaleRestockStalled" => ["mall_aftersale_restock_oldest_seconds > 300", "5m", "critical"],
  "MallAfterSaleRefundBacklog" => ["mall_aftersale_refund_backlog > 0", "10m", "warning"],
  "MallAfterSaleRefundStalled" => ["mall_aftersale_refund_oldest_seconds > 300", "5m", "critical"],
  "MallRefundReviewPending" => ["mall_refund_review_backlog > 0", "1m", "warning"],
  "MallRefundReviewStalled" => ["mall_refund_review_oldest_seconds > 300", "1m", "critical"],
  "MallAC27AConsumedWithoutValidPRE" => ["increase(mall_order_ac27a_consumed_without_valid_pre_total[10m]) > 0", "1m", "warning"],
  "MallAC27ALateShipmentReopened" => ["increase(mall_order_ac27a_late_shipment_reopened_total[10m]) > 0", "1m", "warning"],
  "MallReceiptDisputeOverdue" => ["mall_receipt_dispute_overdue > 0", "5m", "warning"],
  "MallPaymentCapturedUnsettled" => ["mall_payment_captured_unsettled > 0", "5m", "warning"],
  "MallPaymentSettlementFailed" => ["mall_payment_settlement_failed > 0", "5m", "warning"],
  "MallAfterSaleRefundFailedPermanent" => ["increase(mall_aftersale_refund_recovery_total{result=\"failed_permanent\"}[10m]) > 0", "1m", "warning"],
  "MallRefundAdmissionConflict" => ["increase(mall_refund_admission_conflict_total[10m]) > 0", "1m", "warning"],
  "MallRefundReleaseFailed" => ["increase(mall_refund_release_failed_total[10m]) > 0", "1m", "warning"],
}
by_name = rules.to_h { |r| [r["alert"], r] }
required.each do |name, (expr, duration, severity)|
  rule = by_name[name] or abort("missing alert #{name}")
  abort("bad expr for #{name}: #{rule["expr"]}") unless rule["expr"] == expr
  abort("bad for for #{name}: #{rule["for"]}") unless rule["for"] == duration
  abort("bad severity for #{name}") unless rule.dig("labels", "severity") == severity
end
puts "[alerts] OK (#{required.length} backlog rules)"
RUBY

if command -v docker >/dev/null 2>&1; then
  docker run --rm --entrypoint promtool \
    -v "$root/deploy/compose/observability:/work:ro" -w /work \
    "${PROMTOOL_IMAGE:-prom/prometheus:v2.54.1}" test rules alerts_test.yml
elif [ "${REQUIRE_PROMTOOL:-0}" = "1" ]; then
  echo "[alerts] REQUIRE_PROMTOOL=1 but docker/promtool is unavailable" >&2
  exit 1
else
  echo "[alerts] promtool unavailable; structural check only" >&2
fi
