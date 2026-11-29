#!/usr/bin/env bash
# Live #38 check: AI service account can read Catalog but cannot call a write
# method through the ambient waypoint. UAT-only by default.
#
# The narrowed allow-ingress (ADR-0001 §Compensating controls) no longer grants
# namespace-wide access, so gRPC server reflection is not allowed either.
# Probes therefore ship the repo proto into the pod instead of using reflection;
# this keeps the policy surface unchanged (no reflection ALLOW).
set -euo pipefail
NS="${UAT_NS:-mall-uat}"
IMAGE="${AI_MESH_IMAGE:-fullstorydev/grpcurl:v1.9.3}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROTO="${MALL_PROTO:-$ROOT/api/proto/mall/v1/mall.proto}"
CM="${AI_MESH_PROTO_CM:-ai-mesh-protos}"
PODS=(ai-mesh-read ai-mesh-write ai-mesh-pricing ai-mesh-order)
case "$NS" in mall-uat*) ;; *) echo "refusing outside mall-uat" >&2; exit 1;; esac
cleanup() {
  kubectl -n "$NS" delete pod "${PODS[@]}" --ignore-not-found >/dev/null 2>&1 || true
  # The proto ConfigMap is probe tooling, not part of the release: do not leave
  # unmanaged objects behind (that drift is what UAT-TRUST-01 cleaned up).
  kubectl -n "$NS" delete configmap "$CM" --ignore-not-found >/dev/null 2>&1 || true
}
trap cleanup EXIT INT TERM
kubectl -n "$NS" delete pod "${PODS[@]}" --ignore-not-found >/dev/null

kubectl -n "$NS" create configmap "$CM" --from-file=mall.proto="$PROTO" \
  --dry-run=client -o yaml | kubectl apply -f - >/dev/null

# run_probe <pod> <service/method> <host:port>
run_probe() {
  local pod="$1" method="$2" target="$3" json
  json="$(mktemp)"
  cat >"$json" <<JSON
{"spec":{"serviceAccountName":"ai-sa","restartPolicy":"Never","containers":[{"name":"probe","image":"$IMAGE","command":["grpcurl","-plaintext","-import-path","/protos","-proto","mall.proto","-d","{}","$target","$method"],"volumeMounts":[{"name":"protos","mountPath":"/protos"}]}],"volumes":[{"name":"protos","configMap":{"name":"$CM"}}]}}
JSON
  kubectl -n "$NS" run "$pod" --image="$IMAGE" --restart=Never --overrides="$(cat "$json")" >/dev/null
  rm -f "$json"
  for _ in $(seq 1 30); do
    case "$(kubectl -n "$NS" get pod "$pod" -o jsonpath='{.status.phase}' 2>/dev/null)" in
      Succeeded | Failed) break ;;
    esac
    sleep 1
  done
  kubectl -n "$NS" logs "$pod" 2>&1 || true
}

READ="$(run_probe ai-mesh-read mall.v1.CatalogService/ListProducts catalog:9002)"
echo "$READ" | grep -q '"products"' || { echo "AI read failed: $READ"; exit 1; }
echo "AI read allowed"

WRITE="$(run_probe ai-mesh-write mall.v1.CatalogService/CreateProduct catalog:9002)"
echo "$WRITE" | grep -q 'PermissionDenied' || { echo "AI write was not denied: $WRITE"; exit 1; }
echo "AI write denied (PermissionDenied)"

# 2026-11-23 (H5): after narrowing allow-ingress, the AI SA must also lose any
# PricingService write surface (DENY stopgap + no matching ALLOW).
PRICING="$(run_probe ai-mesh-pricing mall.v1.PricingService/LockCoupon pricing:9005)"
echo "$PRICING" | grep -q 'PermissionDenied' || { echo "AI pricing write was not denied: $PRICING"; exit 1; }
echo "AI pricing write denied (PermissionDenied)"

# OrderService/MarkPaid is a settlement write; it must never be reachable from
# the AI SA. The 2026-11-29 drift left it open in mall-uat.
ORDER="$(run_probe ai-mesh-order mall.v1.OrderService/MarkPaid order:9006)"
echo "$ORDER" | grep -q 'PermissionDenied' || { echo "AI order write was not denied: $ORDER"; exit 1; }
echo "AI order write denied (PermissionDenied)"
