#!/usr/bin/env bash
# Run the storefront Playwright suite against a deployed UAT stack.
#
# Required environment (see .github/workflows/frontend-e2e.yml):
#   WEB_BASE_URL / API_BASE_URL / ADMIN_API_BASE_URL
#   SPLIT_SKU_A / SPLIT_SKU_B
#   SHORTAGE_ORDER_NO  (a paid order with a NOTIFIED shortage case)
#   AUTO_T7_ORDER_NO   (an order whose shipment has an AUTO_T7 receipt)
#
# The specs are skipped when their fixture variables are absent; this wrapper
# fails fast so a CI job cannot silently pass without them.
set -euo pipefail

for name in WEB_BASE_URL API_BASE_URL ADMIN_API_BASE_URL SPLIT_SKU_A SPLIT_SKU_B \
  SHORTAGE_ORDER_NO SHORTAGE_DEFAULT_ORDER_NO AUTO_T7_ORDER_NO \
  DISPUTE_ORDER_NO DISPUTE_SHIPMENT_NO DISPUTE_WINDOW_ORDER_NO DISPUTE_WINDOW_SHIPMENT_NO \
  DISPUTE_POST_RECEIPT_ORDER_NO DISPUTE_POST_RECEIPT_SHIPMENT_NO \
  DISPUTE_REJECTED_ORDER_NO DISPUTE_REJECTED_SHIPMENT_NO \
  DISPUTE_ADMIN_ORDER_NO DISPUTE_ADMIN_SHIPMENT_NO; do
  if [ -z "${!name:-}" ]; then
    echo "missing $name" >&2
    exit 2
  fi
done

cd "$(dirname "$0")/../frontend"
pnpm exec playwright test --config=e2e/playwright.config.ts \
  e2e/warehouse-split.spec.ts \
  e2e/checkout-split.spec.ts \
  e2e/shortage.spec.ts \
  e2e/shortage-default.spec.ts \
  e2e/auto-confirm-copy.spec.ts \
  e2e/receipt-dispute.spec.ts
