#!/usr/bin/env bash
# Single source of truth for the repository-local Go environment.
# Usage (must be sourced so exports persist):
#   source scripts/dev-env.sh
# See docs/development.md §1.

_mall_repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

mkdir -p \
  "$_mall_repo_root/.tmp/gotmp" \
  "$_mall_repo_root/.tmp/gopath" \
  "$_mall_repo_root/.tmp/gocache" \
  "$_mall_repo_root/.tmp/modcache" \
  "$_mall_repo_root/.tmp/golangci-cache"

case ":$PATH:" in
  *":$_mall_repo_root/.tmp/bin:"*) ;;
  *) export PATH="$_mall_repo_root/.tmp/bin:$PATH" ;;
esac

export GOCACHE="$_mall_repo_root/.tmp/gocache"
export GOMODCACHE="$_mall_repo_root/.tmp/modcache"
export GOPATH="$_mall_repo_root/.tmp/gopath"
export GOTMPDIR="$_mall_repo_root/.tmp/gotmp"
export GOLANGCI_LINT_CACHE="$_mall_repo_root/.tmp/golangci-cache"
export GOSUMDB=off
export GOFLAGS=-mod=readonly
export GOPROXY=off

unset _mall_repo_root
