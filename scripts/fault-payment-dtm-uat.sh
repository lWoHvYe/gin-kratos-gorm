#!/usr/bin/env bash
# Real Payment/DTM outage injection on the isolated UAT stack only.
# It scales Payment/DTM to zero, verifies fail-closed/retry behavior, and
# restores them in a trap. Caller supplies the gateway port-forward via BASE.
set -euo pipefail
NS="${UAT_NS:-mall-uat}"
DATA_NS="${UAT_DATA_NS:-mall-uat-data}"
BASE="${BASE:-http://127.0.0.1:18090}"

case "$NS" in
  mall-uat*) ;;
  *) echo "refusing fault injection outside an isolated mall-uat namespace" >&2; exit 1 ;;
esac
case "$DATA_NS" in
  mall-uat-data*|mall-uat*) ;;
  *) echo "refusing data access outside the isolated mall-uat data plane" >&2; exit 1 ;;
esac
PAYMENT_REPLICAS="$(kubectl -n "$NS" get deployment/payment -o jsonpath='{.spec.replicas}')"
DTM_REPLICAS="$(kubectl -n "$NS" get deployment/dtm -o jsonpath='{.spec.replicas}')"
PAYMENT_REPLICAS="${PAYMENT_REPLICAS:-1}"
DTM_REPLICAS="${DTM_REPLICAS:-1}"

json() { python3 -c "import json,sys; d=json.load(sys.stdin); print(eval(sys.argv[1], {'d':d}))" "$1"; }

restore() {
  local code=$? ready
  kubectl -n "$NS" scale deployment/payment --replicas="$PAYMENT_REPLICAS" >/dev/null 2>&1 || true
  kubectl -n "$NS" scale deployment/dtm --replicas="$DTM_REPLICAS" >/dev/null 2>&1 || true
  kubectl -n "$NS" rollout status deployment/payment --timeout=180s >/dev/null 2>&1 || true
  kubectl -n "$NS" rollout status deployment/dtm --timeout=180s >/dev/null 2>&1 || true
  ready="$(kubectl -n "$NS" get deployment/payment -o jsonpath='{.status.readyReplicas}' 2>/dev/null || true)"
  if [ "${ready:-0}" -lt "$PAYMENT_REPLICAS" ]; then
    echo "restore: payment ready ${ready:-0}/$PAYMENT_REPLICAS" >&2
    code=1
  fi
  ready="$(kubectl -n "$NS" get deployment/dtm -o jsonpath='{.status.readyReplicas}' 2>/dev/null || true)"
  if [ "${ready:-0}" -lt "$DTM_REPLICAS" ]; then
    echo "restore: dtm ready ${ready:-0}/$DTM_REPLICAS" >&2
    code=1
  fi
  exit "$code"
}
trap restore EXIT INT TERM

UT="$(curl -fsS --max-time 10 -X POST "$BASE/api/v1/auth/login" -H 'Content-Type: application/json' \
  -d '{"username":"demo","password":"user123"}' | json "d['access_token']")"
UH="Authorization: Bearer $UT"

SKU_ID="$(curl -fsS --max-time 10 "$BASE/api/v1/products?page=1&page_size=30" | python3 -c '
import json,sys
d=json.load(sys.stdin)
for p in d.get("products", []):
    for sku in p.get("skus", []):
        if sku.get("stock", 0) > 0:
            print(sku["id"]); raise SystemExit
raise SystemExit("no purchasable sku found")
')"
echo "sku_id=$SKU_ID"

order_status() {
  curl -fsS --max-time 10 "$BASE/api/v1/orders/$1" -H "$UH" | json "d['status']"
}
order_count() {
  kubectl -n "$DATA_NS" exec mysql-0 -- mysql -uroot -proot -N -B mall_order \
    -e 'SELECT COUNT(*) FROM orders' 2>/dev/null
}
place() { # suffix -> "order_no payment_no pay_cent"
  local q id pay o
  q="$(curl -fsS --max-time 10 -X POST "$BASE/api/v1/checkout/preview" -H "$UH" -H 'Content-Type: application/json' \
    -d "{\"items\":[{\"sku_id\":$SKU_ID,\"quantity\":1}],\"address_id\":1}")"
  id="$(echo "$q" | json "d['quote_id']")"; pay="$(echo "$q" | json "d['pay_cent']")"
  o="$(curl -fsS --max-time 30 -X POST "$BASE/api/v1/checkout/place" -H "$UH" -H 'Content-Type: application/json' \
    -H "Idempotency-Key: fault-paydtm-$1-$RANDOM" \
    -d "{\"quote_id\":\"$id\",\"address_id\":1,\"receiver_name\":\"Fault\",\"receiver_phone\":\"13800000000\",\"receiver_address\":\"Shanghai\"}")"
  echo "$(echo "$o" | json "d['order']['order_no']") $(echo "$o" | json "d['payment']['payment_no']") $pay"
}
wait_paid() { # order: PAID is transient (auto-shipment may move it to ALLOCATED)
  local got
  for _ in $(seq 1 60); do
    got="$(order_status "$1")"
    [ "$got" = "PAID" ] || [ "$got" = "ALLOCATED" ] && return 0
    sleep 1
  done
  echo "order $1 did not reach PAID/ALLOCATED (got $got)" >&2
  return 1
}

echo "== Payment outage: callback fails closed, retry after recovery =="
read -r O1 PN1 PAY1 <<<"$(place payment)"
kubectl -n "$NS" scale deployment/payment --replicas=0 >/dev/null
kubectl -n "$NS" wait --for=delete pod -l app.kubernetes.io/name=payment --timeout=120s >/dev/null
CODE=$(curl -sS --max-time 20 -o /dev/null -w '%{http_code}' -X POST \
  "$BASE/api/v1/payments/$PN1/pay" -H "$UH" -H 'Content-Type: application/json' \
  -d "{\"amount_cent\":$PAY1,\"event_id\":\"fault-payment-$PN1\"}" || true)
[ "$CODE" = "503" ] || { echo "mock pay while Payment was down: HTTP $CODE, want 503"; exit 1; }
[ "$(order_status "$O1")" = "PENDING_PAYMENT" ] || { echo "order $O1 changed while Payment was down"; exit 1; }
echo "mock pay failed with HTTP $CODE; order $O1 still PENDING_PAYMENT"
kubectl -n "$NS" scale deployment/payment --replicas="$PAYMENT_REPLICAS" >/dev/null
kubectl -n "$NS" rollout status deployment/payment --timeout=180s >/dev/null
curl -fsS --max-time 20 -X POST "$BASE/api/v1/payments/$PN1/pay" -H "$UH" -H 'Content-Type: application/json' \
  -d "{\"amount_cent\":$PAY1,\"event_id\":\"fault-payment-retry-$PN1\"}" >/dev/null
wait_paid "$O1"
echo "order $O1 paid after Payment returned"

echo "== DTM outage: place fails closed, no order row; retry after recovery =="
kubectl -n "$NS" scale deployment/dtm --replicas=0 >/dev/null
kubectl -n "$NS" wait --for=delete pod -l app.kubernetes.io/name=dtm --timeout=120s >/dev/null
BEFORE=$(order_count)
Q=$(curl -fsS --max-time 10 -X POST "$BASE/api/v1/checkout/preview" -H "$UH" -H 'Content-Type: application/json' \
  -d "{\"items\":[{\"sku_id\":$SKU_ID,\"quantity\":1}],\"address_id\":1}")
QID=$(echo "$Q" | json "d['quote_id']")
CODE=$(curl -sS --max-time 30 -o /dev/null -w '%{http_code}' -X POST "$BASE/api/v1/checkout/place" -H "$UH" \
  -H 'Content-Type: application/json' -H "Idempotency-Key: fault-dtm-down-$RANDOM" \
  -d "{\"quote_id\":\"$QID\",\"address_id\":1,\"receiver_name\":\"Down\",\"receiver_phone\":\"13800000000\",\"receiver_address\":\"Shanghai\"}" || true)
[ "$CODE" = "503" ] || { echo "place while DTM was down: HTTP $CODE, want 503"; exit 1; }
AFTER=$(order_count)
[ "$BEFORE" = "$AFTER" ] || { echo "order row changed while DTM was down: $BEFORE -> $AFTER"; exit 1; }
echo "place failed closed with HTTP $CODE; order count unchanged ($AFTER)"
kubectl -n "$NS" scale deployment/dtm --replicas="$DTM_REPLICAS" >/dev/null
kubectl -n "$NS" rollout status deployment/dtm --timeout=180s >/dev/null
read -r O2 PN2 PAY2 <<<"$(place dtm-recovered)"
[ -n "$O2" ] || { echo "place did not recover after DTM returned"; exit 1; }
echo "order $O2 placed after DTM returned"

echo "payment/DTM fault injection passed"
