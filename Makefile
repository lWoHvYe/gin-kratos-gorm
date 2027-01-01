SHELL := /bin/bash

GO ?= go
IMAGE_REGISTRY ?= mall
IMAGE_TAG ?= dev
K8S_REMOTE ?= root@10.211.55.29
# Follow the host Go configuration (e.g. https://goproxy.cn,direct in China).
# Docker does not inherit the host GOPROXY or HTTP proxy automatically; it is
# passed explicitly to the image build below.
GOPROXY ?= $(shell go env GOPROXY)
# Standard proxy env: Docker CLI uses it for daemon/base-image pulls; the
# Makefile also passes it to RUN steps. Loopback is rewritten for containers.
BUILD_HTTP_PROXY = $(subst 127.0.0.1,host.docker.internal,$(subst localhost,host.docker.internal,$(HTTP_PROXY)))
BUILD_HTTPS_PROXY = $(subst 127.0.0.1,host.docker.internal,$(subst localhost,host.docker.internal,$(HTTPS_PROXY)))
DOCKER_BUILD_PROXY_ARGS = $(if $(HTTP_PROXY),--build-arg HTTP_PROXY=$(BUILD_HTTP_PROXY) --build-arg HTTPS_PROXY=$(BUILD_HTTPS_PROXY) --build-arg NO_PROXY=$(NO_PROXY))

COMPOSE_DIR := deploy/compose
COMPOSE_ENV_ARG := $(if $(wildcard $(COMPOSE_DIR)/.env),--env-file $(COMPOSE_DIR)/.env,)
COMPOSE := docker compose $(COMPOSE_ENV_ARG) \
	-f $(COMPOSE_DIR)/infra.yml \
	-f $(COMPOSE_DIR)/services.yml

SERVICES := gateway admin identity catalog inventory cart pricing order payment fulfillment aftersales seckill
AI_REPO ?= ../mall-ai
INFRA_SERVICES := mysql redis nats dtm
OBS_SERVICES := prometheus alertmanager grafana
K8S_DIR := deploy/k8s
K8S_MALL_VALUES := $(K8S_DIR)/charts/mall/values-single-node.yaml
K8S_INFRA_VALUES := $(K8S_DIR)/charts/infra/values-single-node.yaml
K8S_MALL_HA_VALUES := $(K8S_DIR)/charts/mall/values-ha.yaml
K8S_INFRA_HA_VALUES := $(K8S_DIR)/charts/infra/values-ha.yaml

.DEFAULT_GOAL := help

ifndef CI
# Local builds must not depend on an agent remembering to source a script.
# Keep these paths in sync with scripts/dev-env.sh and docs/development.md §1.
TMP_DIR := $(CURDIR)/.tmp
$(shell mkdir -p "$(TMP_DIR)/gotmp" "$(TMP_DIR)/gopath" "$(TMP_DIR)/gocache" "$(TMP_DIR)/modcache" "$(TMP_DIR)/golangci-cache")
override GOCACHE := $(TMP_DIR)/gocache
override GOMODCACHE := $(TMP_DIR)/modcache
override GOPATH := $(TMP_DIR)/gopath
override GOTMPDIR := $(TMP_DIR)/gotmp
override GOLANGCI_LINT_CACHE := $(TMP_DIR)/golangci-cache
override PATH := $(TMP_DIR)/bin:$(PATH)
override GOFLAGS := -mod=readonly
override GOSUMDB := off
export GOCACHE GOMODCACHE GOPATH GOTMPDIR GOLANGCI_LINT_CACHE PATH GOFLAGS GOSUMDB
endif

.PHONY: help build test fmt fmt-check ci-fmt vet run-infra run-observability \
	run-gateway run-admin run-service run-all db-reset dtm-smoke dtm-contract alerts-check contract-check e2e-phase15 e2e-warehouse-split create-split-fixture check-split-concurrency fault-split-uat rehearse-c-migration test-migrate-runner concurrency-phase15 test-race test-payment-production-guard test-integration chaos verify wire proto arch migrations-check seed-demo clean api-check \
	verify-ci wire-fresh proto-fresh \
	k8s-images k8s-import k8s-render k8s-lint k8s-render-ha k8s-lint-ha k8s-ha-verify k8s-deploy mesh-smoke \
	frontend-install frontend-build frontend-test frontend-images seckill-s1 seckill-s2 seckill-s3 seckill-integration status \
	governance-check governance-check-test

help:
	@echo "mall - Go microservice mall (Kratos + Gin + database/sql + DTM)"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  build                             build every service into ./bin"
	@echo "  test                              run unit tests (go test ./...)"
	@echo "  fmt                               gofmt all Go sources"
	@echo "  fmt-check                         fail when gofmt would change files"
	@echo "  ci-fmt                            fmt-check over the CI range (cmd internal api/gen)"
	@echo "  vet                               run go vet ./..."
	@echo "  run-infra                         start mysql, redis, nats, dtm"
	@echo "  run-observability                 start prometheus + grafana (profile)"
	@echo "  run-gateway                       build and start gateway + dependencies"
	@echo "  run-admin                         build and start admin + dependencies"
	@echo "  run-service SERVICE=identity      build and start one service + dependencies"
	@echo "  run-all                           build and start the full application stack"
	@echo "  dtm-smoke                         manual happy-path DTM smoke (stack must be up)"
	@echo "  dtm-contract                      static DTM wiring guard"
	@echo "  e2e-phase15                       Phase 1.5 B-end/C-end/return E2E (gateway/admin URLs)"
	@echo "  concurrency-phase15               prove two simultaneous checkouts do not oversell"
	@echo "  test-race                         unit tests with the race detector"
	@echo "  test-payment-production-guard     non-dev payment/gateway/seckill startup fail-fast smoke"
	@echo "  test-integration                  dependency-backed integration tests"
	@echo "  chaos                             NATS outage + Redis outage chaos (Docker)"
	@echo "  arch                              architecture/import guard"
	@echo "  migrations-check                  outbox migrations only where the table exists"
	@echo "  seed-demo                         apply the demo catalog to the k3s MySQL"
	@echo "  ambient-recover                   recover expired Ambient workload certs"
	@echo "  wire                              regenerate Wire injectors for gateway/admin/order/payment"
	@echo "  proto                             regenerate api/gen from api/proto (requires protoc)"
	@echo "  verify                            fmt-check + vet + test + build + arch + dtm-contract"
	@echo "  verify-ci                         verify + ci-fmt + lint-new + wire/proto freshness + governance-check"
	@echo "                                    (Go/Docs workflows' offline checks; integration and vuln scan stay separate)"
	@echo "  governance-check                  docs/governance objective checks (BASE_SHA for diff check)"
	@echo "  governance-check-test             unit tests for the governance checker"
	@echo "  k8s-images                        build service and migration images for Kubernetes"
	@echo "  k8s-import                        import images into a remote k3s containerd"
	@echo "  k8s-render                        render Helm charts for the single-node values"
	@echo "  k8s-lint                          helm lint Kubernetes charts"
	@echo "  k8s-render-ha                     render the opt-in HA values overlays"
	@echo "  k8s-lint-ha                       helm lint the opt-in HA values overlays"
	@echo "  k8s-ha-verify                     assert HA topology renders without a cluster"
	@echo "  k8s-deploy                        install/upgrade charts into an existing cluster"
	@echo "  mesh-smoke                        run the Kubernetes/Ambient smoke script"
	@echo "  frontend-install                  install pnpm workspace dependencies"
	@echo "  frontend-build                    typecheck and build admin/storefront"
	@echo "  frontend-test                     run frontend unit tests"
	@echo "  frontend-images                   build admin-web/storefront-web images"
	@echo "  seckill-s1                        smoke seckill activity/bucket/warmup"
	@echo "  seckill-s2                        smoke seckill admission/idempotency"
	@echo "  seckill-s3                        smoke qualification -> order -> payment"
	@echo "  seckill-integration               run S1 + S2 + S3 integration smokes"
	@echo "  status                            print repo/cluster/access handoff summary"
	@echo "  clean                             remove ./bin"
	@echo ""
	@echo "Compose files: $(COMPOSE_DIR)/infra.yml + $(COMPOSE_DIR)/services.yml"
	@echo "Optional: cp $(COMPOSE_DIR)/.env.example $(COMPOSE_DIR)/.env"

build:
	@mkdir -p bin
	@set -e; for svc in $(SERVICES); do \
		echo ">> go build -o bin/$$svc ./cmd/$$svc"; \
		$(GO) build -o bin/$$svc ./cmd/$$svc; \
	done

test:
	$(GO) test ./...

fmt:
	@gofmt -l -w $$(find cmd internal -name '*.go')

fmt-check:
	@out=$$(gofmt -l cmd internal); \
	if [ -n "$$out" ]; then \
		echo "gofmt required for:"; echo "$$out"; exit 1; \
	fi

ci-fmt:
	@out=$$(gofmt -l cmd internal api/gen); \
	if [ -n "$$out" ]; then \
		echo "gofmt required for:"; echo "$$out"; exit 1; \
	fi

vet:
	$(GO) vet ./...

run-infra:
	$(COMPOSE) up -d --wait $(INFRA_SERVICES)

run-observability:
	$(COMPOSE) --profile observability up -d --wait $(OBS_SERVICES)

run-gateway:
	$(COMPOSE) up -d --build gateway

run-admin:
	$(COMPOSE) up -d --build admin

run-service:
	@if [ -z "$(SERVICE)" ]; then \
		echo "usage: make run-service SERVICE=<name>"; \
		echo "services: $(SERVICES)"; \
		exit 1; \
	fi
	@case " $(SERVICES) ai " in \
		*" $(SERVICE) "*) ;; \
		*) echo "unknown SERVICE=$(SERVICE)"; echo "services: $(SERVICES) ai"; exit 1 ;; \
	esac
	$(COMPOSE) up -d --build $(SERVICE)

run-all:
	$(COMPOSE) up -d --build

arch:
	./scripts/check-architecture.sh

migrations-check:
	./scripts/check-migrations.sh

wire:
	$(GO) run github.com/google/wire/cmd/wire ./cmd/gateway ./cmd/admin ./cmd/order ./cmd/payment

proto-guard:
	python3 scripts/check-proto-evolution.py

proto-baseline:
	python3 scripts/check-proto-evolution.py --write

proto:
	protoc --proto_path=api/proto --proto_path=third_party \
		--go_out=api/gen --go_opt=paths=source_relative \
		--go-grpc_out=api/gen --go-grpc_opt=paths=source_relative \
		api/proto/mall/v1/mall.proto \
		api/proto/mall/v1/refund_ops.proto \
		api/proto/mall/v1/refund_case.proto

api-check:
	@cd api && $(GO) mod verify && $(GO) build ./... && $(GO) vet ./...
	@echo "api-check: OK (api module builds standalone)"

lint:
	golangci-lint run --config .golangci.yml ./...

lint-new:
	@case "$(BASE_SHA)" in ""|0000000000000000000000000000000000000000) echo "BASE_SHA required"; exit 2;; esac
	golangci-lint run --new-from-rev="$(BASE_SHA)" --config .golangci.yml ./...

verify: fmt-check vet test test-race build arch dtm-contract migrations-check proto-guard api-check contracts-ai-check
	@echo "verify: OK"

# Local mirror of the CI workflows' offline checks. Unlike `verify`, it also
# runs the checks CI would otherwise run after a green verify: lint against a
# base revision (default origin/main), Wire and protobuf generation freshness,
# the full CI gofmt range, and the Docs governance check. Integration tests
# (MySQL/NATS/Redis), the UAT E2E suite and govulncheck stay separate because
# they need external services or the network.
verify-ci: ci-fmt wire-fresh proto-fresh
	@BASE_SHA="$${BASE_SHA:-origin/main}" $(MAKE) --no-print-directory lint-new
	@BASE_SHA="$${BASE_SHA:-origin/main}" $(MAKE) --no-print-directory governance-check governance-check-test
	@$(MAKE) --no-print-directory verify
	@echo "verify-ci: OK"

wire-fresh: wire
	@git diff --exit-code -- cmd

proto-fresh: proto
	@git diff --exit-code -- api/gen

governance-check:
	python3 scripts/governance_check.py --base "$(BASE_SHA)"

governance-check-test:
	python3 scripts/test_governance_check.py

dtm-smoke:
	./scripts/dtm-smoke.sh

e2e-phase15:
	./scripts/e2e-phase15.sh

e2e-warehouse-split:
	./scripts/e2e-warehouse-split.sh

e2e-uat:
	./scripts/e2e-uat.sh

create-split-fixture:
	./scripts/create-split-fixture.sh

check-split-concurrency:
	./scripts/check-split-concurrency.sh

fault-split-uat:
	./scripts/fault-split-uat.sh

fault-split-worker-uat:
	./scripts/fault-split-worker-uat.sh

rehearse-c-migration:
	./scripts/rehearse-c-migration.sh

test-migrate-runner:
	./scripts/test-migrate-runner.sh

test-payment-production-guard:
	./scripts/payment-production-guard-smoke.sh

concurrency-phase15:
	./scripts/concurrency-phase15.sh

dtm-contract:
	./scripts/check-dtm-contract.sh

alerts-check:
	./scripts/check-alerts.sh

contract-check:
	./scripts/check-contracts.sh

contracts-ai-check:
	./scripts/check-contracts-ai.sh --self-test
	./scripts/check-contracts-ai.sh

chaos:
	./scripts/chaos-nats.sh
	./scripts/chaos-redis.sh

catalog-stock-rebuild:
	$(GO) run ./cmd/catalog-stock-rebuild -dsn "$$CATALOG_MYSQL_DSN" -inventory "$${INVENTORY_ADDR:-inventory:9003}"

seed-demo:
	./scripts/seed-demo-catalog.sh --k8s

ambient-recover:
	./scripts/ambient-recover.sh

test-integration:
	@test -n "$$TEST_MYSQL_DSN" || (echo "set TEST_MYSQL_DSN, e.g. root:root@tcp(127.0.0.1:3306)/mall_integration_test?parseTime=true&loc=UTC" >&2; exit 1)
	@echo ">> payment production startup guard (no live dependencies)"
	./scripts/payment-production-guard-smoke.sh
	@echo ">> outbox lease + relay (MySQL, NATS)"
	TEST_NATS_URL=$${TEST_NATS_URL:-nats://127.0.0.1:4222} \
		TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" outbox)" \
		$(GO) test ./internal/platform/outbox -run 'TestClaim|TestMark|TestPrune|TestAppend|TestRelay' -count=1
	@echo ">> consumer DLQ (NATS)"
	TEST_NATS_URL=$${TEST_NATS_URL:-nats://127.0.0.1:4222} \
		$(GO) test ./internal/platform/consumer -run TestConsumerDeadLetters -count=1
	@echo ">> seckill admission Lua (Redis)"
	TEST_REDIS_ADDR=$${TEST_REDIS_ADDR:-127.0.0.1:6379} \
		$(GO) test ./internal/services/seckill -run TestReserveScript -count=1
	@echo ">> seckill reconciliation repair (MySQL+Redis)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" seckill)" \
		TEST_REDIS_ADDR=$${TEST_REDIS_ADDR:-127.0.0.1:6379} \
		$(GO) test ./internal/services/seckill -run TestReconcile -count=1
	@echo ">> seckill worker/recovery/expiry/DLQ/consumers (MySQL+NATS+Redis)"
	TEST_REQUIRE_INTEGRATION=1 \
		TEST_NATS_URL=$${TEST_NATS_URL:-nats://127.0.0.1:4222} \
		TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" seckill-worker)" \
		TEST_REDIS_ADDR=$${TEST_REDIS_ADDR:-127.0.0.1:6379} \
		$(GO) test -race ./internal/services/seckill -run 'TestSeckillWorker|TestSeckillExpiry|TestSeckillQualificationRecovery|TestRecoveryDLQ|TestRecoveryPaid|TestRecoveryCancelled' -count=1
	@echo ">> seckill per_user_limit single-item contract (MySQL+Redis)"
	TEST_REQUIRE_INTEGRATION=1 \
		TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" seckill-limit)" \
		TEST_REDIS_ADDR=$${TEST_REDIS_ADDR:-127.0.0.1:6379} \
		$(GO) test -race ./internal/services/seckill -run 'TestSeckillPerUserLimit' -count=1
	@echo ">> inventory seckill/compensation/ledger (MySQL)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" inventory)" $(GO) test ./internal/services/inventory -run 'TestExpiry|TestCancelConfirmed|TestReleaseHeld|TestQualificationRelease|TestConcurrentRelease|TestReleaseTxClosed|TestTccCancelConfirm|TestCompensationHandler|TestConfirmConsumerNATS|TestConfirmConsumerMultiSKUOperation|TestConfirmConsumerUsesEventWarehouse|TestConfirmConsumerMissingWarehouse|TestConfirmHandler|TestOrderCancelledConsumerNATS|TestArchiveLedger|TestConfirmOperation|TestCancelOperation|TestOperationTx|TestReplayMissing|TestReplaySameSKU|TestReplayLegacyUnknownSkuAfterDoneKeepsConflictPrecedence|TestOperationRetry|TestConcurrentConfirm|TestOperationScope|TestAllocateOrder|TestAC0|TestReservationAndOperationKeysIncludeWarehouse|TestCheckOrderReadyFailsClosedOnHeld' -count=1
	@echo ">> order settlement + shipping permits (MySQL)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" order)" $(GO) test ./internal/services/order -run 'TestShippingPermit|TestBlockShipment|TestAuthorizeShipment|TestRefundProjection|TestAvailableActions|TestTccCancelKeepsLifecycle|TestFulfillmentGroupShadow|TestMultiGroupShadow|TestGroupShipmentProjection|TestGroupRefundStateProjection|TestListOrdersScansAllColumns|TestPricingConfirmationTaskCreatedOnSettlement|TestSettleZeroUsesSettlementIdentity|TestAdmitRefund|TestPaymentRefundedSettlesCommitment|TestAC45TccConfirmRejectsSecondPayment|TestAC|TestCreateOrderSagaSubmits|TestCreateOrderInner|TestCancelOrderInner|TestCreateOrderConcurrent|TestQueueInventoryConfirmPersistsWarehouseID' -count=1
	@echo ">> payment settlement read (MySQL)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" payment)" $(GO) test ./internal/services/payment -run 'TestGetPaymentByOrder|TestRefundOrderAllocatesAcrossCapturedIntents|TestListOrderIntentsReturnsAllStatuses|TestSettlementTaskClaimFinish|TestAC_C7|TestAC_C8|TestAC_S3|TestAC_S4' -count=1
	@echo ">> after-sales amount/restock/refund protocol (MySQL)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" aftersales)" $(GO) test -race ./internal/services/aftersales -count=1
	@echo ">> fulfillment shipping permit (MySQL)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" fulfillment)" $(GO) test ./internal/services/fulfillment -run 'TestShipRequiresOrderPermit|TestShipUsesShipmentGroup|TestCreateShipmentValidatesGroupWarehouseAndItems|TestCancelCreatedShipmentOnlyVoidsDraft|TestCancelIfCreatedOnlyCancelsCreated|TestAC' -count=1
	@echo ">> catalog stock projection (MySQL)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" catalog)" $(GO) test ./internal/services/catalog -run 'TestStockProjectionRejectsOlderVersion|TestKeysetPaginationBothReaders' -count=1
	@echo ">> pricing quote cleanup (MySQL)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" pricing)" $(GO) test ./internal/services/pricing -run TestCleanupQuotesRemovesOnlyExpiredRetention -count=1
	@echo ">> pricing promotion per_user_limit independence (MySQL)"
	TEST_REQUIRE_INTEGRATION=1 \
		TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" pricing-limit)" \
		$(GO) test -race ./internal/services/pricing -run 'TestPromotionPerUserLimit' -count=1
	@echo ">> cart add/update/draft/outbox (MySQL)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" cart)" $(GO) test -race ./internal/services/cart -run 'TestCart|TestConfirm|TestAdd|TestClear|TestDraft' -count=1
	@echo ">> identity auth/logout/last-admin (MySQL)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" identity)" $(GO) test -race ./internal/services/identity -run 'TestRefresh|TestOld|TestLastAdmin|TestLogoutOneSession|TestExpiredRefresh|TestAuthMiddleware|TestIdentityMethod|TestAddress' -count=1
	@echo ">> cross-service AC-58 chain (MySQL, two disposable DBs)"
	TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" chain)" $(GO) test -race ./internal/integration -run 'TestAC58' -count=1
	@echo ">> seckill recovery cross-service convergence (MySQL+Redis+NATS, real services)"
	TEST_REQUIRE_INTEGRATION=1 \
		TEST_NATS_URL=$${TEST_NATS_URL:-nats://127.0.0.1:4222} \
		TEST_REDIS_ADDR=$${TEST_REDIS_ADDR:-127.0.0.1:6379} \
		TEST_MYSQL_DSN="$$($$PWD/scripts/test-dsn.sh "$$TEST_MYSQL_DSN" seckill-recovery)" \
		$(GO) test -race ./internal/integration -run 'TestSeckillRecovery' -count=1

test-race:
	$(GO) test -race -p 1 ./internal/services/... ./internal/platform/...

db-reset:
	@echo ">> removing containers and named volumes for project mall"
	$(COMPOSE) down -v --remove-orphans
	@echo ">> starting mysql; init scripts re-apply databases and migrations"
	$(COMPOSE) up -d --wait mysql

k8s-images:
	@set -e; for svc in $(SERVICES); do \
		echo ">> docker build --build-arg SERVICE=$$svc --build-arg GOPROXY=$(GOPROXY) $(DOCKER_BUILD_PROXY_ARGS) -t $(IMAGE_REGISTRY)/$$svc:$(IMAGE_TAG) ."; \
		docker build --build-arg SERVICE=$$svc --build-arg GOPROXY=$(GOPROXY) $(DOCKER_BUILD_PROXY_ARGS) -t $(IMAGE_REGISTRY)/$$svc:$(IMAGE_TAG) .; \
	done
	@echo ">> docker build ai ($(AI_REPO))"
	docker build $(DOCKER_BUILD_PROXY_ARGS) -t $(IMAGE_REGISTRY)/ai:$(IMAGE_TAG) $(AI_REPO)
	docker build $(DOCKER_BUILD_PROXY_ARGS) -f $(K8S_DIR)/images/migrate/Dockerfile -t $(IMAGE_REGISTRY)/migrate:$(IMAGE_TAG) .

k8s-import:
	@set -e; for image in $(addprefix $(IMAGE_REGISTRY)/,$(SERVICES) ai) $(IMAGE_REGISTRY)/migrate; do \
		echo ">> import $$image:$(IMAGE_TAG)"; \
		docker save "$$image:$(IMAGE_TAG)" | ssh $(K8S_REMOTE) "k3s ctr -n k8s.io images import -"; \
	done

k8s-render:
	helm template mall $(K8S_DIR)/charts/mall -n mall -f $(K8S_MALL_VALUES) > /tmp/mall-rendered.yaml
	helm template mall-infra $(K8S_DIR)/charts/infra -n mall-data -f $(K8S_INFRA_VALUES) > /tmp/mall-infra-rendered.yaml
	@echo "rendered /tmp/mall-rendered.yaml and /tmp/mall-infra-rendered.yaml"

k8s-lint:
	helm lint $(K8S_DIR)/charts/mall -f $(K8S_MALL_VALUES)
	helm lint $(K8S_DIR)/charts/infra -f $(K8S_INFRA_VALUES)

k8s-render-ha:
	helm template mall $(K8S_DIR)/charts/mall -n mall -f $(K8S_MALL_HA_VALUES) > /tmp/mall-ha-rendered.yaml
	helm template mall-infra $(K8S_DIR)/charts/infra -n mall-data -f $(K8S_INFRA_HA_VALUES) > /tmp/mall-infra-ha-rendered.yaml
	@echo "rendered /tmp/mall-ha-rendered.yaml and /tmp/mall-infra-ha-rendered.yaml"

k8s-lint-ha:
	helm lint $(K8S_DIR)/charts/mall -f $(K8S_MALL_HA_VALUES)
	helm lint $(K8S_DIR)/charts/infra -f $(K8S_INFRA_HA_VALUES)

k8s-ha-verify:
	./scripts/k8s-ha-verify.sh

k8s-deploy:
	kubectl apply -f $(K8S_DIR)/manifests/namespaces.yaml
	helm upgrade --install mall-infra $(K8S_DIR)/charts/infra -n mall-data -f $(K8S_INFRA_VALUES) --wait --timeout 5m
	helm upgrade --install mall $(K8S_DIR)/charts/mall -n mall -f $(K8S_MALL_VALUES) --wait --timeout 5m
	# Same-tag dev images are not pulled automatically; restart after import.
	kubectl -n mall rollout restart deployment

mesh-smoke:
	./scripts/k8s-smoke.sh

frontend-install:
	cd frontend && pnpm install

frontend-build:
	cd frontend && pnpm build

frontend-test:
	cd frontend && pnpm test

frontend-images:
	cd frontend && docker build --platform linux/amd64 -f apps/admin-web/Dockerfile -t mall/admin-web:dev .
	cd frontend && docker build --platform linux/amd64 -f apps/storefront-web/Dockerfile -t mall/storefront-web:dev .

seckill-s1:
	./scripts/seckill-s1.sh

seckill-s2:
	./scripts/seckill-s2.sh

seckill-s3:
	./scripts/seckill-s3.sh

seckill-integration: seckill-s1 seckill-s2 seckill-s3

status:
	./scripts/bootstrap-context.sh

clean:
	rm -rf bin
