# UAT Release record — 2026-12-13 (backfill/security batch)

> **范围：仅 UAT（`mall-uat`），不是生产 Release。** 生产 cutover/secret/告警 receiver 未做；不得据此声称生产已发布。

| 项 | 值 |
|---|---|
| release_id | `UAT-RELEASE-2026-12-13-02` |
| 环境 | `mall-uat` + `mall-uat-data` |
| candidate commit | `6150a53` |
| CI | Go / Docs / Frontend on `6150a53` **success** |
| 批准人/日期 | 人类 2026-12-13（“已push，开始UAT”） |
| scope | 全部 14 个 Go 服务 + migrate + admin-web/storefront-web；identity/cart/gateway/admin/aftersales 的安全与契约修复 |
| helm | release `uat` revision 12（`mall-0.1.0`） |
| migrations | identity `0006_user_roles_role_index.sql`；payment `0014_settlement_replay_legacy.sql`；migrate job complete |

## Images（local docker image ID → imported into k3s）

| service | image ID |
|---|---|
| identity | `b05ffb7e757e` |
| gateway | `94faccf6cdd3` |
| cart | `dd1c085c97b0` |
| admin | `f15dfbaa95a6` |
| aftersales | `f7dfa7e5802d` |
| order | `a00d1c7eff76` |
| payment | `deba2d5113c9` |
| catalog | `8176723376ed` |
| inventory | `4b1b61c30061` |
| pricing | `ecff614c81bb` |
| fulfillment | `20b8551bf2b7` |
| seckill | `81fb225540ba` |
| ai | `40b972eefc62` |
| migrate | `e8f169b3a1c5` |
| admin-web | `940b9d9eec8f` |
| storefront-web | `d6e8dd983991` |

All deployments rolled out 1/1; `IDENTITY_AUTH_REQUIRED=true` on identity.

## Deploy method

- `make k8s-images IMAGE_REGISTRY=mall IMAGE_TAG=dev` with explicit `HTTP_PROXY`/`HTTPS_PROXY` and local `DOCKER_CONFIG`.
- frontends built from `frontend/` with their Dockerfiles.
- SSH to node unavailable; imported all images via the documented **no-SSH privileged `image-loader` fallback** (UAT-only).
- `helm upgrade uat ... -f values-single-node.yaml -f deploy/k8s/uat/values-mall.yaml --wait`.
- `kubectl rollout restart` + `rollout status` for all 16 app deployments.

## Migration reconciliation (UAT-only)

Two pre-existing files had drifted from the UAT ledger; both tables were empty:

- `aftersales/0015_refund_ops_commands.sql`: UAT table had old `PREPARE/COMMIT` check; dropped/recreated with current `APPLY`, ledger checksum updated.
- `order/0026_refund_ops.sql`: UAT tables had old branch/result enums and no `refund_ops_commands`; dropped/recreated empty tables with current DDL, ledger checksum updated.
- Then `migrate-uat` completed; identity 0006 / payment 0014 applied normally.

**Production must not copy this manual reconciliation**: produce forward migrations or a documented ledger repair after verifying table contents.

## Smoke

| Check | Result |
|---|---|
| `uat.mall.local/healthz` | 200 `{"status":"ok"}` |
| storefront `/` | 200 |
| admin `/admin/` | 200 |
| gateway `/readyz` via port-forward | 200, dependencies ready |
| payment `/readyz` | 200 |
| register new user | 201 |
| login + `/api/v1/cart` | 200 |
| admin login + `/api/admin/v1/users` | 200 |
| admin self-disable `" disabled "` | 400 `cannot disable the current admin account` |
| admin `/after-sales`, `/orders`, `/payments/refunds` | 200 |
| all app deployments | 1/1 Ready |

## Known limitations

- No full UAT browser E2E / refund / restock / seckill / AI scenario in this run; only API smoke.
- Production blockers remain: refund cutover, production secrets, Alertmanager receiver/on-call, production Release record.
- UAT-only image-loader fallback and manual migration reconciliation are not production procedures.

## Rollback

Prior images remain available by digest; `kubectl -n mall-uat rollout undo deployment/<svc>` or restore the previous Helm revision 11.
