#!/usr/bin/env bash
# Seed a C-end visible 48h default-refund shortage case (AC-30).
# It rewrites one demo-owned order's G1 shortage case to RESOLVED_REFUND with a
# REFUNDING projection; the integration test owns the worker path, this fixture
# owns the browser visibility path.
set -euo pipefail

DB_NS="${UAT_DB_NS:-mall-uat-data}"
DB_POD="${UAT_DB_POD:-mysql-0}"
KUBECTL="${KUBECTL:-kubectl}"
OUT="${FIXTURE_ENV:-/tmp/shortage-default-fixture.env}"

command -v "$KUBECTL" >/dev/null || { echo "kubectl is required" >&2; exit 2; }
$KUBECTL -n "$DB_NS" get pod "$DB_POD" >/dev/null 2>&1 || {
  echo "missing $DB_NS/$DB_POD" >&2; exit 2
}
sql() { $KUBECTL -n "$DB_NS" exec "$DB_POD" -- mysql -uroot -proot -N -e "$1" 2>/dev/null; }

DEMO_ID="$(sql "SELECT id FROM mall_identity.users WHERE username='demo' LIMIT 1")"
[ -n "$DEMO_ID" ] || { echo "demo user not found" >&2; exit 2; }

ORDER_NO="$(sql "SELECT o.order_no
  FROM mall_order.orders o
  JOIN mall_order.order_fulfillment_groups g ON g.order_no = o.order_no AND g.group_no = 'G1'
  WHERE o.user_id = $DEMO_ID AND o.status = 'ALLOCATED'
  ORDER BY o.created_at DESC LIMIT 1")"
[ -n "$ORDER_NO" ] || { echo "no demo allocated order with G1" >&2; exit 2; }

sql "DELETE FROM mall_order.order_shortage_cases WHERE order_no='$ORDER_NO' AND group_no='G1';
INSERT INTO mall_order.order_shortage_cases
  (order_no, group_no, status, resolution, reason, restock_eta, notified_at,
   choose_deadline_at, detected_at, notify_deadline_at, refund_state, refunded_at)
VALUES
  ('$ORDER_NO','G1','RESOLVED_REFUND','REFUND','OUT_OF_STOCK',NULL,
   NOW(3)-INTERVAL 49 HOUR, NOW(3)-INTERVAL 1 HOUR, NOW(3)-INTERVAL 49 HOUR,
   NOW(3)-INTERVAL 49 HOUR, 'NONE', NOW(3));"

printf 'SHORTAGE_DEFAULT_ORDER_NO=%s\n' "$ORDER_NO" | tee "$OUT"
