#!/usr/bin/env bash
# Seed deterministic UAT fixtures for the AC-22 receipt-dispute E2E.
#
# It selects demo-owned orders with fulfillment groups and a shipment, then
# rewrites three dedicated shipments:
#   - DISPUTE_ORDER_NO:            DELIVERED (carrier), no receipt, in window
#   - DISPUTE_WINDOW_ORDER_NO:     DELIVERED 25h ago, no receipt (open must 422)
#   - DISPUTE_POST_RECEIPT_ORDER_NO: receipt CONFIRMED (AUTO_T7), in window
#   - DISPUTE_REJECTED_ORDER_NO:   DELIVERED, in window (REJECTED branch)
#   - DISPUTE_ADMIN_ORDER_NO:      DELIVERED, in window (Admin UI resolve)
# Old disputes/receipts on these shipments are removed first, so reruns are safe.
set -euo pipefail

DB_NS="${UAT_DB_NS:-mall-uat-data}"
DB_POD="${UAT_DB_POD:-mysql-0}"
KUBECTL="${KUBECTL:-kubectl}"
OUT="${FIXTURE_ENV:-/tmp/receipt-dispute-fixture.env}"

command -v "$KUBECTL" >/dev/null || { echo "kubectl is required" >&2; exit 2; }
$KUBECTL -n "$DB_NS" get pod "$DB_POD" >/dev/null 2>&1 || {
  echo "missing $DB_NS/$DB_POD" >&2; exit 2
}

sql() {
  $KUBECTL -n "$DB_NS" exec "$DB_POD" -- mysql -uroot -proot -N -e "$1" 2>/dev/null
}

DEMO_ID="$(sql "SELECT id FROM mall_identity.users WHERE username='demo' LIMIT 1")"
[ -n "$DEMO_ID" ] || { echo "demo user not found" >&2; exit 2; }

pick_shipment() {
  local exclude="${1:-}"
  local extra=""
  [ -n "$exclude" ] && extra="AND s.shipment_no NOT IN ($exclude)"
  sql "SELECT s.shipment_no, s.order_no
    FROM mall_fulfillment.shipments s
    JOIN mall_order.orders o ON o.order_no = s.order_no
    JOIN mall_order.order_fulfillment_groups g
      ON g.order_no = s.order_no AND g.group_no = s.fulfillment_group_no
    WHERE o.user_id = $DEMO_ID AND o.status IN ('PAID','ALLOCATED','SHIPPED')
      AND s.status IN ('CREATED','SHIPPED') $extra
    ORDER BY o.created_at DESC LIMIT 1"
}

IFS=$'\t' read -r SHIP_IN ORDER_IN <<<"$(pick_shipment)"
IFS=$'\t' read -r SHIP_WIN ORDER_WIN <<<"$(pick_shipment "'$SHIP_IN'")"
IFS=$'\t' read -r SHIP_POST ORDER_POST <<<"$(pick_shipment "'$SHIP_IN','$SHIP_WIN'")"
IFS=$'\t' read -r SHIP_REJ ORDER_REJ <<<"$(pick_shipment "'$SHIP_IN','$SHIP_WIN','$SHIP_POST'")"
IFS=$'\t' read -r SHIP_ADMIN ORDER_ADMIN <<<"$(pick_shipment "'$SHIP_IN','$SHIP_WIN','$SHIP_POST','$SHIP_REJ'")"
for pair in "$SHIP_IN:$ORDER_IN" "$SHIP_WIN:$ORDER_WIN" "$SHIP_POST:$ORDER_POST" \
  "$SHIP_REJ:$ORDER_REJ" "$SHIP_ADMIN:$ORDER_ADMIN"; do
  [ -n "${pair%%:*}" ] && [ -n "${pair##*:}" ] || {
    echo "not enough demo orders/shipments with fulfillment groups" >&2; exit 2
  }
done

for ship in "$SHIP_IN" "$SHIP_WIN" "$SHIP_POST" "$SHIP_REJ" "$SHIP_ADMIN"; do
  sql "DELETE FROM mall_fulfillment.delivery_disputes WHERE shipment_no='$ship';
       DELETE FROM mall_fulfillment.shipment_receipts WHERE shipment_no='$ship';"
done

# In-window carrier delivery, no receipt.
sql "UPDATE mall_fulfillment.shipments
  SET status='SHIPPED', track_status='DELIVERED',
      delivered_at=NOW(3)-INTERVAL 1 HOUR, delivery_source='CARRIER_DELIVERED',
      version=version+1
  WHERE shipment_no='$SHIP_IN';"

# Outside the 24h dispute window.
sql "UPDATE mall_fulfillment.shipments
  SET status='SHIPPED', track_status='DELIVERED',
      delivered_at=NOW(3)-INTERVAL 25 HOUR, delivery_source='CARRIER_DELIVERED',
      version=version+1
  WHERE shipment_no='$SHIP_WIN';"

# REJECTED and Admin-UI fixtures: in-window carrier delivery, no receipt.
for ship in "$SHIP_REJ" "$SHIP_ADMIN"; do
  sql "UPDATE mall_fulfillment.shipments
    SET status='SHIPPED', track_status='DELIVERED',
        delivered_at=NOW(3)-INTERVAL 1 HOUR, delivery_source='CARRIER_DELIVERED',
        version=version+1
    WHERE shipment_no='$ship';"
done

# Post-receipt (AUTO_T7) case, still inside the 15-day post-receipt window.
sql "UPDATE mall_fulfillment.shipments
  SET status='RECEIVED', track_status='DELIVERED',
      delivered_at=NOW(3)-INTERVAL 1 HOUR, delivery_source='', version=version+1
  WHERE shipment_no='$SHIP_POST';
  INSERT INTO mall_fulfillment.shipment_receipts
    (shipment_no, source, evidence_ref, confirmed_at)
    VALUES ('$SHIP_POST','AUTO_T7','AC22-FIXTURE',NOW(3));"

cat >"$OUT" <<ENV
DISPUTE_ORDER_NO=$ORDER_IN
DISPUTE_SHIPMENT_NO=$SHIP_IN
DISPUTE_WINDOW_ORDER_NO=$ORDER_WIN
DISPUTE_WINDOW_SHIPMENT_NO=$SHIP_WIN
DISPUTE_POST_RECEIPT_ORDER_NO=$ORDER_POST
DISPUTE_POST_RECEIPT_SHIPMENT_NO=$SHIP_POST
DISPUTE_REJECTED_ORDER_NO=$ORDER_REJ
DISPUTE_REJECTED_SHIPMENT_NO=$SHIP_REJ
DISPUTE_ADMIN_ORDER_NO=$ORDER_ADMIN
DISPUTE_ADMIN_SHIPMENT_NO=$SHIP_ADMIN
ENV
cat "$OUT"
