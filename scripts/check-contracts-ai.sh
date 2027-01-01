#!/bin/sh
# Pre-main version gate for the bound C-B contract module
# (github.com/lWoHvYe/mall-ai/contracts/ai). SPEC-0042 SSE2-AC-11 / research R5.
#
# Decision matrix:
#   semver tag (vX.Y.Z)                  -> PASS (both modes)
#   registered draft pseudo-version      -> PASS in dev mode (+ disclosure),
#                                           FAIL with --require-tag (main gate)
#   any other pseudo-version / replace   -> FAIL (both modes)
#
# The registered draft SHA mirrors mall-ai contracts/ai/cb/BINDING.md (FROZEN).
# Remove REGISTERED_DRAFT when contracts/ai v1.1.0 is tagged and consumed (T023).
set -eu
if [ -n "${GOMOD_FILE:-}" ]; then
  _dir=$(CDPATH= cd -- "$(dirname -- "$GOMOD_FILE")" && pwd)
  GOMOD_ABS="$_dir/$(basename -- "$GOMOD_FILE")"
  export GOMOD_ABS
fi
cd "$(dirname "$0")/.."

MODULE='github.com/lWoHvYe/mall-ai/contracts/ai'
REGISTERED_DRAFT_SHA='e52bc1c'

mode='dev'
if [ "${1:-}" = '--require-tag' ]; then
  mode='require-tag'
fi

if [ "${1:-}" = '--self-test' ]; then
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  script=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/$(basename -- "$0")
  mkdir -p "$tmp/good" "$tmp/draft" "$tmp/bad"
  printf 'require (\n\t%s v1.1.0\n)\n' "$MODULE" > "$tmp/good/go.mod"
  printf 'require (\n\t%s v1.0.1-0.20270101073409-%s\n)\n' "$MODULE" "$REGISTERED_DRAFT_SHA" > "$tmp/draft/go.mod"
  printf 'require (\n\t%s v1.0.1-0.20990101000000-deadbeefdead\n)\nreplace %s => ../somewhere\n' "$MODULE" "$MODULE" > "$tmp/bad/go.mod"

  ( cd "$tmp/good" && GOMOD_FILE=go.mod sh "$script" >/dev/null && GOMOD_FILE=go.mod sh "$script" --require-tag >/dev/null ) \
    || { echo "self-test: semver tag should pass in both modes" >&2; exit 1; }
  ( cd "$tmp/draft" && GOMOD_FILE=go.mod sh "$script" >/dev/null ) \
    || { echo "self-test: registered draft must pass in dev mode" >&2; exit 1; }
  if ( cd "$tmp/draft" && GOMOD_FILE=go.mod sh "$script" --require-tag >/dev/null 2>&1 ); then
    echo "self-test: registered draft must FAIL with --require-tag" >&2; exit 1
  fi
  if ( cd "$tmp/bad" && GOMOD_FILE=go.mod sh "$script" >/dev/null 2>&1 ); then
    echo "self-test: unregistered/replace must fail in dev mode" >&2; exit 1
  fi
  echo "check-contracts-ai: self-test OK"
  exit 0
fi

# GOMOD_FILE lets the self-test run against fixtures; normal runs read go.mod.
gomod=${GOMOD_ABS:-go.mod}
line=$(grep -E "^[[:space:]]*${MODULE} v" "$gomod" | head -1 || true)
if [ -z "$line" ]; then
  echo "$gomod has no require line for $MODULE (regression? consumer deleted the binding)" >&2
  exit 1
fi
if grep -E "^[[:space:]]*replace[[:space:]]+${MODULE}" "$gomod" >/dev/null 2>&1; then
  echo "FAIL: replace directive for $MODULE is not allowed (lock the published version)" >&2
  exit 1
fi
version=$(echo "$line" | awk '{print $2}')

case "$version" in
  v[0-9]*.[0-9]*.[0-9]*)
    if echo "$version" | grep -q -- '-0\.'; then
      echo "check-contracts-ai: draft binding $MODULE@$version"
      case "$version" in
        *"$REGISTERED_DRAFT_SHA"*)
          if [ "$mode" = 'require-tag' ]; then
            echo "FAIL (--require-tag): $MODULE is bound to the frozen DRAFT $version." >&2
            echo "Before merging to main: bump to the formal tag (contracts/ai v1.1.0, T023/T031) and re-run." >&2
            exit 1
          fi
          echo "  registered draft of BINDING FROZEN $REGISTERED_DRAFT_SHA — allowed on feature branches only"
          ;;
        *)
          echo "FAIL: $MODULE@$version is a pseudo-version that does not match the BINDING-registered draft ($REGISTERED_DRAFT_SHA)." >&2
          echo "Re-binding requires the contract owner (mall-ai BINDING.md); do not silently follow a newer draft." >&2
          exit 1
          ;;
      esac
    else
      echo "check-contracts-ai: $MODULE@$version (semver tag) — PASS"
    fi
    ;;
  *)
    echo "FAIL: unexpected version form for $MODULE: $version" >&2
    exit 1
    ;;
esac
