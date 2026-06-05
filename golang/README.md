# OSS Backend（Go）

> **OSS** = Operation Support System（專案原名 ITS）。
>
> NECSL-ITS → set-usc 風格重構。
> 以一張主檔 `its_mst_ware_house`（倉庫主檔）跑通 **Supabase 式 Generic CRUD**，
> 並完整搭起 `api / scheduler / worker` 三進入點 + PostgreSQL 18 讀寫分離 + KeyDB + RabbitMQ。
>
> coding style、agent skill 規範（見 `.skills/`）與系統架構。
> 詳細規格見 [`.spec/SPEC.md`](.spec/SPEC.md)。

---

## 1. 架構

```mermaid
flowchart LR
    Client["🖥️ Client (Vue3 / curl)"] -->|"Bearer PASETO"| API["⚙️ cmd/api (Gin)"]
    API -->|"GORM 寫"| PGW["🐘 PG18 Primary (RW)"]
    API -->|"GORM 讀 (dbresolver)"| PGR["🐘 PG18 Replica (RO)"]
    API <-->|"token / session"| KEYDB["⚡ KeyDB"]
    PGW -.->|"streaming replication"| PGR
    SCHED["⏱️ cmd/scheduler (cron)"] -->|"publish"| MQ["🐰 RabbitMQ (oss:tasks)"]
    MQ -->|"consume (ack/requeue)"| WORKER["🚶 cmd/worker"]
    WORKER -->|"GORM"| PGW
    SCHED --> PGW
```

| 進入點 | 角色 |
|---|---|
| `cmd/api` | Gin REST API：PASETO 認證 + RBAC + 稽核 + Generic CRUD |
| `cmd/scheduler` | robfig/cron：每分鐘投遞 `WAREHOUSE_HEARTBEAT` 示範任務到 RabbitMQ，並寫 `schedule_log` |
| `cmd/worker` | RabbitMQ consumer：收到任務後查 `its_mst_ware_house` 筆數（示範 queue→worker→DB 串通），at-least-once |

- **PostgreSQL 18 讀寫分離**：`gorm.io/plugin/dbresolver`，寫→primary、讀→replica；dev compose 以真實 streaming replication 提供副本。
- **KeyDB**：cache / token / session（`jti:` / `force_logout:` key prefix）。
- **RabbitMQ**：任務佇列（durable queue + persistent message + prefetch 公平分派）。

---

## 2. 一鍵啟動（Docker）

```bash
# 於 golang/ 目錄
make docker-up        # = docker compose --env-file .docker/.env.dev -f .docker/docker-compose.dev.yml up -d --build
```

啟動順序：`postgres-primary`（健康）→ `postgres-replica`（pg_basebackup）/ `db-migrate`（跑 `migrations/*.up.sql`）→ `db-seed`（灌 5 筆倉庫）→ `api` / `scheduler` / `worker`。

| 服務 | Port |
|---|---|
| API | http://localhost:8080 （健康檢查 `/healthz`） |
| PostgreSQL Primary / Replica | 5432 / 5433 |
| KeyDB | 6379 |
| RabbitMQ（AMQP / 管理介面） | 5672 / http://localhost:15672 （oss / osspassword） |

```bash
make docker-down      # 停止並清掉 volume（-v）
```

> **讀寫分離降級**：若本機無法順利建立 replica，將 compose 內 `api` 的 `DATABASE_RO_URL` 設為空字串即可退回單庫（程式自動不掛 dbresolver）。

---

## 3. Generic CRUD 示範（Supabase 式）

```bash
# 1) 登入取得 access token（bootstrap admin；初次登入 change_password_required=true，token 仍可用）
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@oss.example","password":"admin12345"}' \
  | sed -n 's/.*"access_token":"\([^"]*\)".*/\1/p')

AUTH="Authorization: Bearer $TOKEN"

# 2) 列表（分頁 + 多欄 OR 模糊 q + 排序）
curl -s "http://localhost:8080/api/v1/ware-houses?page=1&page_size=10&order=ware_house_code.asc" -H "$AUTH"

# 3) 各種過濾（PostgREST 風）
curl -s "http://localhost:8080/api/v1/ware-houses?ware_house_name.ilike=臺北" -H "$AUTH"   # ILIKE
curl -s "http://localhost:8080/api/v1/ware-houses?business_no=711"          -H "$AUTH"   # 精確比對
curl -s "http://localhost:8080/api/v1/ware-houses?q=物流"                    -H "$AUTH"   # 跨 SearchFields OR

# 4) 建立
curl -s -X POST http://localhost:8080/api/v1/ware-houses -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"ware_house_code":"WH900","ware_house_name":"宜蘭物流中心","person":"黃小強","business_no":"711"}'

# 5) 單筆 / 更新 / 刪除（:id 為回應中的 id）
curl -s "http://localhost:8080/api/v1/ware-houses/1" -H "$AUTH"
curl -s -X PUT  "http://localhost:8080/api/v1/ware-houses/1" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"ware_house_code":"WH001","ware_house_name":"臺北物流中心(更新)","business_no":"711"}'
curl -s -X DELETE "http://localhost:8080/api/v1/ware-houses/1" -H "$AUTH"   # 軟刪除（deleted_at）
```

統一回應信封：

```jsonc
{ "success": true,
  "data": [ /* rows */ ],
  "meta": { "page": 1, "page_size": 10, "total": 5 },
  "request_id": "…", "timestamp": 1717400000 }
```

### 新增一張主檔的步驟（Recipe）

1. `migrations/0000NN_xxx.up.sql` + `.down.sql` 建表（含 `deleted_at` 軟刪除）。
2. `internal/model/xxx.go` 寫 GORM model + `TableName()`。
3. `internal/routes/routes.go` 的 `genericEntities` map 加一行 `EntityConfig`。
4. （選用）需流程/驗證 → 寫自訂 handler。

---

## 4. 本機開發（不走 Docker）

```bash
# 需自備 PostgreSQL / KeyDB / RabbitMQ，並在 golang/.env 設定連線（godotenv 讀 CWD 的 .env）
make build            # 編譯 bin/{api,scheduler,worker}
make run-api          # go run ./cmd/api
make test             # go test -race -cover ./...
make lint             # golangci-lint（.golangci.yml）
make sec              # gosec + govulncheck
```

---

## 5. 專案結構

```
golang/
├── cmd/{api,scheduler,worker}/main.go   三進入點
├── internal/
│   ├── handler/      generic_crud.go（Supabase 式 CRUD 引擎）+ auth/user/rbac + query helpers
│   ├── service/      business / auth / user / rbac
│   ├── repository/   business（generic）/ user / rbac / audit
│   ├── model/        user / rbac / warehouse / system(LogAudit, ScheduleLog)
│   ├── middleware/   auth(PASETO) / rbac / audit / trace / cors / rate_limit / body_limit / security_headers
│   ├── routes/       routes.go（EntityConfig 註冊表）
│   ├── keydb/        dial（cache/token）
│   ├── rabbitmq/     producer / consumer（任務佇列）
│   ├── dto/          auth_dto
│   └── config/       config.go（env 載入）
├── pkg/{response,paseto,logger}/
├── migrations/       000001_init_auth … 000005_its_mst_ware_house（.up/.down）
├── seeds/            seeder_ware_house.sql
├── .docker/          api/scheduler/worker Dockerfile + docker-compose.dev.yml + initdb + .env.dev(.example)
├── .skills/          團隊規範（AGENT_SKILL_BACKEND / PG_PERFORMANCE / DEPLOYMENT）
├── .spec/SPEC.md     本切片規格
├── Makefile  .golangci.yml  go.mod
```

---

## 6. 對齊 set-usc 規範重點

- 分層 `handler → service → repository → model/dto`；參數化查詢 + 欄位白名單（`isSafeIdent`）。
- PASETO v4 local（非 JWT）+ KeyDB JTI 可即時撤銷；bcrypt cost ≥ 12；`crypto/rand`。
- 統一 `pkg/response` 信封；稽核 middleware（before/after snapshot + 敏感欄位遮蔽）。
- 三進入點 + Graceful Shutdown + 健康檢查；migration 必附 down；多階段 Docker + 非 root。
