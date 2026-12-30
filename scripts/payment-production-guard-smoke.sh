#!/usr/bin/env bash
# Prove that payment/gateway/seckill refuse to start in non-dev when this build
# has no real production payment provider. The gate runs in config.Load, before
# listeners, DB/Redis/NATS clients, workers, or payment intents. No live
# dependency is required: these builds must fail before touching them.
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

go_bin="${GO:-go}"
app_env="${PAYMENT_GUARD_APP_ENV:-production}"
tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

for svc in payment gateway seckill; do
  echo ">> build cmd/$svc"
  "$go_bin" build -o "$tmpdir/$svc" "./cmd/$svc"
done

for svc in payment gateway seckill; do
  echo ">> $svc must fail closed in APP_ENV=$app_env"
  log="$tmpdir/$svc.log"
  set +e
  env -i \
    PATH="$PATH" \
    HOME="${HOME:-/tmp}" \
    APP_ENV="$app_env" \
    LOG_LEVEL="${LOG_LEVEL:-error}" \
    JWT_SECRET="0123456789abcdef0123456789abcdef" \
    PAYMENT_SECRET="payment-production-guard-smoke-secret" \
    SECKILL_TOKEN_SECRET="fedcba9876543210fedcba9876543210" \
    PAYMENT_MOCK_ENABLED="false" \
    GRPC_ADDR="127.0.0.1:0" \
    HTTP_ADDR="127.0.0.1:0" \
    MYSQL_DSN="bad-user:bad-pass@tcp(198.51.100.1:3306)/no_such_db?parseTime=true&timeout=100ms" \
    REDIS_ADDR="198.51.100.1:6379" \
    NATS_URL="nats://198.51.100.1:4222" \
    DTM_ADDRESS="198.51.100.1:36790" \
    "$tmpdir/$svc" >"$log" 2>&1
  status=$?
  set -e

  if [ "$status" -eq 0 ]; then
    echo "FAIL: $svc started successfully in APP_ENV=$app_env" >&2
    cat "$log" >&2
    exit 1
  fi
  for needle in \
    "no production payment provider" \
    "for $svc in APP_ENV=$app_env" \
    "mock payments are dev-only"; do
    if ! grep -Fq -- "$needle" "$log"; then
      echo "FAIL: $svc error output missing: $needle" >&2
      cat "$log" >&2
      exit 1
    fi
  done
  echo "PASS: $svc exited $status with the fail-closed provider error"
done

echo "payment production guard smoke: PASS"
