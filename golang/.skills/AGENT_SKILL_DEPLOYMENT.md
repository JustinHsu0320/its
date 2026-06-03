# Golang 後端正式環境部署 Agent Skill

> **版本**：1.0.0
> **最後更新**：2026-05-18
> **適用範圍**：SET-USC Backend Production Deployment（兩臺 AP + MIS HAProxy + 外部 PG/Scylla/KeyDB Cluster）
> **配套文件**：
> - `.spec/SPEC.md` §15 Docker Compose 配置
> - `.doc/security-specification.md` §1.3 系統架構

---

## 目錄

1. [部署架構與責任邊界](#1-部署架構與責任邊界)
2. [部署前置條件 checklist](#2-部署前置條件-checklist)
3. [必填 env 與密鑰產生 SOP](#3-必填-env-與密鑰產生-sop)
4. [Compose 設計重點 — 為何這樣寫](#4-compose-設計重點--為何這樣寫)
5. [部署指令序列](#5-部署指令序列)
6. [啟動後驗證 SOP](#6-啟動後驗證-sop)
7. [已知坑與診斷 / 解法](#7-已知坑與診斷--解法)
8. [Migration 修復 SOP](#8-migration-修復-sop)
9. [跟 MIS 溝通模板](#9-跟-mis-溝通模板)
10. [Roll-back / 下線](#10-roll-back--下線)
11. [Log 解讀指南](#11-log-解讀指南)
12. [重啟與 env reload 的差異](#12-重啟與-env-reload-的差異)

---

## 1. 部署架構與責任邊界

### 1.1 拓樸

```
┌───────────────────────────────────────────────────────────┐
│  外部 / 公司內網 client                                    │
│  https://set-usc.ptc-nec.com.tw                            │
└────────────────────┬──────────────────────────────────────┘
                     │ TCP 443 (TLS)
                     ▼
┌───────────────────────────────────────────────────────────┐
│  MIS HAProxy (10.2.60.13)                                  │
│  - 終端 TLS（/usr/local/etc/haproxy/certs/haproxy.pem）   │
│  - frontend fe_https bind *:443                            │
│  - ACL: /api/* → set_usc_api  其他 → set_usc_frontend     │
│  - option forwardfor（必須）                              │
│  - haproxy.cfg 由 MIS 維護                                │
└────────────────────┬──────────────────────────────────────┘
                     │ TCP host:port (active-active)
        ┌────────────┴────────────┐
        ▼                         ▼
┌──────────────────┐    ┌──────────────────┐
│  AP01            │    │  AP02            │
│  set-usc-1.ptc-… │    │  set-usc-2.ptc-… │
│                  │    │                  │
│  :8081 → api     │    │  :8081 → api     │
│  :8080 → fe      │    │  :8080 → fe      │
│  docker NAT 進   │    │  docker NAT 進   │
│  各 container    │    │  各 container    │
└──────────┬───────┘    └──────────┬───────┘
           │                       │
           └───────┬───────────────┘
                   │ 出 docker network
                   ▼
┌───────────────────────────────────────────────────────────┐
│  外部 Cluster（MIS 維護，不在 compose 內）                │
│  - PG: postgresql-4.ptc-nec.com.tw:6442 (RW) / :6443 (RO) │
│  - Scylla: scylladb-{1,2,3}.ptc-nec.com.tw:9042 (TLS)     │
│  - KeyDB: keydb-6379 container (TLS, cluster mode, no auth)│
│    在 email-proxy-network bridge 內，AP 加入即可 DNS 解析 │
└───────────────────────────────────────────────────────────┘
```

### 1.2 責任邊界

| 我方負責 | MIS 負責 |
|---|---|
| `golang/.docker/` compose / Dockerfile / env | HAProxy 機器、cfg、cert、ACL |
| Container 對 host 暴露 `:8081` (api) / `:8080` (fe) | PostgreSQL / ScyllaDB / KeyDB cluster 維運與帳密提供 |
| 應用層密鑰（PASETO / ENCRYPTION_KEY / TWO_FA_HMAC_SECRET）產生 | 外部 DNS（`set-usc.ptc-nec.com.tw` → HAProxy VIP） |
| 應用層程式碼、migration | 對外 firewall / VLAN ACL |
| Schema migration 操作 | Microsoft Graph API 應用註冊與 admin consent |

### 1.3 兩臺 AP 是 active-active

- 共用同一份 `.env.prod`（特別是 `PASETO_SYMMETRIC_KEY` / `ENCRYPTION_KEY` / `TWO_FA_HMAC_SECRET` **必須兩臺一致**，否則 Token 跨主機驗證失敗）
- `WORKER_ID` / `KEYDB_CONSUMER_NAME` 兩臺相同；Redis Stream consumer group 規則：誰先 `XREADGROUP` 到就誰執行
- HAProxy backend pool 把兩臺都列入 `server ap1-api ... check` + `server ap2-api ... check`
- **`scheduler` 例外：只能跑一臺**。它用 in-process `robfig/cron`，無 leader 選舉 / 分散式鎖；兩臺都起會各 fire 一次、投遞兩組不同 TaskID 的任務 → worker 重複消費（報表寄兩封、mail_sync 重跑）。
  - 對策：`scheduler` service 標 `profiles: ["scheduler"]`，**預設不啟動**。指定一臺為「排程主機」帶 `--profile scheduler up -d`；另一臺不帶 profile。
  - 排程主機 / scheduler 故障時不會自動轉移，需手動在另一臺補帶 profile 拉起，並確認原機 scheduler 已停（`docker compose ps`）避免雙跑。

---

## 2. 部署前置條件 checklist

> 部署前在 AP 主機跑這份 checklist；任何一項失敗 → 先解決再 deploy。

```bash
echo "=== A. External cluster connectivity ==="
nc -zv postgresql-4.ptc-nec.com.tw 6442    # PG RW
nc -zv postgresql-4.ptc-nec.com.tw 6443    # PG RO
nc -zv scylladb-1.ptc-nec.com.tw 9042
nc -zv scylladb-2.ptc-nec.com.tw 9042
nc -zv scylladb-3.ptc-nec.com.tw 9042

echo "=== B. MIS-managed external docker networks ==="
docker network inspect email-proxy-network >/dev/null && echo "email-proxy-network OK" || echo "MISSING"
docker network inspect haproxy-network >/dev/null 2>&1 && echo "haproxy-network OK（注意：本專案 compose 不用它）"

echo "=== C. KeyDB CA pem readable ==="
test -r /data/keydb/keydb-6379/certs/ca.pem && echo "KeyDB CA OK" || echo "MISSING"
openssl x509 -in /data/keydb/keydb-6379/certs/ca.pem -noout -subject -dates

echo "=== D. Scylla CA pem readable ==="
test -r /data/scylladb/certs/ca.pem && echo "Scylla CA OK" || echo "MISSING（建檔見 §3.5）"

echo "=== E. KeyDB container 健康 ==="
docker inspect keydb-6379 --format '{{.State.Health.Status}}'  # 應為 healthy

echo "=== F. AP host port 8080 / 8081 沒被佔用 ==="
ss -tln | grep -E ':8080|:8081' && echo "佔用中，先停掉" || echo "OK"
```

**全部過了才能 `up -d --build`。**

---

## 3. 必填 env 與密鑰產生 SOP

### 3.1 兩個 hard blocker（不填服務起得來但沒人能登入）

| 欄位 | 不填的後果 |
|---|---|
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | `ensureAdminUser` skip → DB 沒任何 admin 帳號 |
| `MS_GRAPH_*`（4 欄）+ `TWO_FA_ENABLED=true` | OTP mailer fallback Noop → 使用者收不到 2FA 6 碼，登入死在第二階段 |

MS Graph 未到位的 bootstrap 對策：

```diff
# 方案 A（推薦）：暫關 2FA
- TWO_FA_ENABLED=true
+ TWO_FA_ENABLED=false

# 方案 B：開 admin bypass（admin 可繞，一般使用者仍無法登入）
+ TWO_FA_ADMIN_BYPASS_ENABLED=true
+ TWO_FA_ADMIN_BYPASS_CODE=<openssl rand -hex 4>
+ TWO_FA_ADMIN_BYPASS_NOTIFY_EMAILS=<你的信箱>
```

### 3.2 應用層密鑰（兩臺 AP 必須相同）

```bash
echo "PASETO_SYMMETRIC_KEY=$(openssl rand -hex 32)"
echo "ENCRYPTION_KEY=$(openssl rand -base64 32 | head -c 32)"
echo "TWO_FA_HMAC_SECRET=$(openssl rand -hex 32)"
```

三個都填入 `.env.prod` 對應欄位。**寫一份、scp 到另一臺**，不要兩臺各自 generate。

### 3.3 完整必填欄位 audit

```bash
cd /data/set-usc/golang/.docker
grep -E "^(POSTGRES_PASSWORD|SCYLLA_PASSWORD|PASETO_SYMMETRIC_KEY|ENCRYPTION_KEY|TWO_FA_HMAC_SECRET|ADMIN_EMAIL|ADMIN_PASSWORD|TRUSTED_PROXIES|KEYDB_HOST|KEYDB_CA_CERT_PATH|CORS_ALLOWED_ORIGINS)=" .env.prod \
  | awk -F= '{if($2=="") print "MISSING: "$1; else print "OK: "$1}'
```

### 3.4 `TRUSTED_PROXIES` 設定要點

HAProxy 以 host:port 連 backend → docker NAT 後 container 看到的 source IP 是 docker bridge gateway（172.x.x.1）+ HAProxy host IP（10.x.x.x）。

```env
TRUSTED_PROXIES=172.16.0.0/12,10.0.0.0/8
```

- `172.16.0.0/12` 涵蓋 docker default + user-defined bridge
- `10.0.0.0/8` 涵蓋公司內網段 + HAProxy host

**不能設成 `0.0.0.0/0`**，會讓 X-Forwarded-For 偽造可信。

### 3.5 Scylla CA pem 建檔（MIS 給的是 PEM 字串，不是檔案）

```bash
mkdir -p /data/scylladb/certs
cat > /data/scylladb/certs/ca.pem <<'EOF'
-----BEGIN CERTIFICATE-----
...(MIS 給的字串貼進來)
-----END CERTIFICATE-----
EOF

# 對齊 KeyDB cert 的 owner/group/mode；container 內 nobody 透過 group_add 1001 才能讀
chown -R root:1001 /data/scylladb/certs
chmod 750 /data/scylladb/certs
chmod 640 /data/scylladb/certs/ca.pem

# 驗證
openssl x509 -in /data/scylladb/certs/ca.pem -noout -subject -dates
```

> **熱坑**：用 heredoc 貼 cert 時注意 `EOF` 那行**前面要有換行**，不要寫成 `...-----END CERTIFICATE-----EOF`，會把 EOF 黏到 cert 內。openssl 雖能容忍，但 gocql 載入時可能失敗。

---

## 4. Compose 設計重點 — 為何這樣寫

### 4.1 `name: set-usc` top-level

固定 project name，不靠執行目錄名。從 `.docker/` 跑時 worker 不會變成 `docker-worker-1`，而是 `set-usc-worker-1`。

### 4.2 `worker` 不設 `container_name`

worker `deploy.replicas: 2` 與固定 `container_name` 在 Compose v2 嚴格驗證互斥（`can't set container_name and worker as container name must be unique`）。worker 由 docker 自動編號為 `set-usc-worker-1` / `-2`。

api / scheduler 單副本，保留 `container_name` 以利 HAProxy backend 解析（雖然這次 HAProxy 用 host:port，但保留以利未來切換）。

`scheduler` 另標 `profiles: ["scheduler"]`，預設不啟動（見 §1.3）——避免兩臺 AP 各跑一個 scheduler 造成 cron 重複觸發。只有排程主機 `docker compose ... --profile scheduler up -d` 才會起它。

### 4.3 `set-usc-network` 非 external

我方專屬內部 bridge，不該跨 compose 共用。寫成 `driver: bridge` 讓 compose 自動建/清。若宣告 external 但 host 沒先 `docker network create`，`up` 會直接 fail（`network declared as external, but could not be found`）。

### 4.4 `email-proxy-network` external（MIS 維護）

KeyDB container `keydb-6379` 在這個 network 內，我方 service 加入即可 Docker DNS 解析 `keydb-6379:6379`。

### 4.5 HAProxy 不用 Docker DNS、用 host:port

MIS HAProxy 在另一臺機器，無法解析 docker DNS。對策：
- api: `ports: "8081:8080"`
- frontend: `ports: "8080:80"`
- 不需加入 `haproxy-network`
- haproxy.cfg backend 用 `server ap1-api set-usc-1.ptc-nec.com.tw:8081 check`

### 4.6 `group_add: ["1001"]` 對 api/scheduler/worker/db-migrate 都加

MIS keydb-6379 / scylladb container 在 host 上的 cert 目錄 group=1001（從 `docker inspect ... GroupAdd: [1001]` 推出）。我方 image 跑 `USER nobody (UID 65534)` 預設不在此 group → 讀 ca.pem permission denied → fatal。`group_add: 1001` 讓 nobody 取得 supplementary group。

### 4.7 db-migrate 也要掛 networks

db-migrate service 若不掛 networks，會用 default bridge 連不到 10.2.6.x 的 PG cluster（log 顯示 `connection timeout`）。加 `set-usc-network` + `email-proxy-network` 解決。

### 4.8 migration glob 寫 `*.up.sql` 不是 `*.sql`

字典序 `d < u`，`*.sql` 會先掃所有 `.down.sql` 再跑 `.up.sql`，等於每次部署都先 DROP 再 CREATE，資料被洗光。配套：`psql -v ON_ERROR_STOP=1` 避免 SQL 錯誤被 `|| echo` 吞掉。

---

## 5. 部署指令序列

### 5.1 首次部署（AP01）

```bash
# 1. clone + 切到對應 commit
cd /data/set-usc && git pull origin main

# 2. 建立必要的 host 目錄與 cert
mkdir -p /data/scylladb/certs    # 內容見 §3.5

# 3. 設定 .env.prod（從 .env.prod.example 起 + §3.1 / §3.2 補密鑰）
cd golang/.docker
cp .env.prod.example .env.prod   # 第一次部署用
vim .env.prod                     # 填密鑰、admin email/pw、MIS 給的連線資訊

# 4. 過 §2 checklist

# 5. 啟動（AP01 為排程主機，帶 --profile scheduler 才會起 scheduler；見 §1.3）
docker compose --env-file .env.prod -f docker-compose.prod.yml --profile scheduler up -d --build

# 6. 等 build + start（首次 build 約 2-3 分鐘）
sleep 60
docker compose -p set-usc -f docker-compose.prod.yml ps
```

### 5.2 AP02 部署

只需要：
1. `git pull` 同 commit
2. **複製** AP01 的 `.env.prod` 過來（**不要重新 generate 密鑰**）
3. `docker compose --env-file .env.prod -f docker-compose.prod.yml up -d --build`
   —— **不帶** `--profile scheduler`，AP02 不起 scheduler（避免與 AP01 重複投遞，見 §1.3）。

---

## 6. 啟動後驗證 SOP

由內到外 4 個 level：

### Level 1: 容器狀態

```bash
docker compose -p set-usc -f docker-compose.prod.yml ps
```

預期：
- 排程主機 (AP01)：api / scheduler / 2× worker 都 Up healthy；db-migrate Exited (0)。
- 另一臺 (AP02)：api / 2× worker Up healthy；**無 scheduler**（profile 未啟用，正常現象）；db-migrate Exited (0)。

### Level 2: API log 起跑乾淨

```bash
docker logs --tail 50 set-usc-api 2>&1 | head -30
```

要看到（按順序）：
- ✅ `Starting SET-USC API Server...`
- ✅ `Database migrations applied successfully`
- ✅ `Database (RW) connected successfully`
- ✅ `Database (RO) replica registered successfully`
- ⚠️ `ScyllaDB connection failed`（CA 還沒解決時可接受 warn）
- ✅ `API Server listening` port 8080

**不可出現**：
- ❌ `Failed to build KeyDB client`（CA permission）
- ❌ `keydb producer ping: ERR SELECT is not allowed`（DB index 沒設 0）
- ❌ `Dirty database version`（migration 未清乾淨）
- ❌ `Failed to set trusted proxies`（CIDR 格式錯）

### Level 3: AP 主機自我測

```bash
curl -i http://localhost:8081/healthz   # API → 200 + JSON
curl -i http://localhost:8080/healthz   # Frontend → 200 + ok
```

### Level 4: 外部走 HAProxy 完整鏈

從外部裝置（Windows PowerShell）：

```powershell
Resolve-DnsName set-usc.ptc-nec.com.tw
Test-NetConnection -ComputerName 10.2.60.13 -Port 443 -InformationLevel Detailed
curl.exe -ki https://set-usc.ptc-nec.com.tw/api/v1/healthz
curl.exe -ki https://set-usc.ptc-nec.com.tw/
```

**從 AP host 內不測 Level 4** — AP 在內網沒繞 HAProxy 的路徑，會 connection refused，不代表系統壞。

### 速率限制 / Client IP 驗證

```bash
# 從外部連打 120 次
for i in $(seq 1 120); do
  curl -s -o /dev/null -w "%{http_code}\n" https://set-usc.ptc-nec.com.tw/api/v1/healthz
done | sort | uniq -c
# 預期：100 個 200 + 20 個 429
# 全 200 → TRUSTED_PROXIES 沒生效 / HAProxy cfg 缺 option forwardfor
```

---

## 7. 已知坑與診斷 / 解法

> 全部都是這次 deploy 真實踩過的，按出現順序排。

### 7.1 `version: "3.9"` obsolete warning

Compose v2 不再參考 `version` 欄位。直接刪。

### 7.2 `container_name + deploy.replicas:2` 互斥

```
services.deploy.replicas: can't set container_name and worker as container name must be unique
```

worker 不設 `container_name`，auto-name 為 `set-usc-worker-1` / `-2`。

### 7.3 `network set-usc-network declared as external, but could not be found`

我方專屬 network 不該宣告 external，改 `driver: bridge` 讓 compose 自動建。

### 7.4 db-migrate connection timeout

```
psql: error: connection to server failed: Operation timed out
```

db-migrate service 沒掛 networks → 走 default bridge 連不到 10.2.6.x。加 `networks: [set-usc-network, email-proxy-network]`。

### 7.5 migration glob 跑到 `.down.sql`

```
[Migration] Executing: /migrations/000001_init_auth.down.sql
```

compose 寫 `for f in /migrations/*.sql` 會字典序先掃 down.sql。改 `*.up.sql` + 加 `psql -v ON_ERROR_STOP=1`。

### 7.6 KeyDB `permission denied` 讀 ca.pem

```
keydb tls config: read CA cert "/app/tls/keydb/ca.pem": permission denied
```

MIS cert 目錄 group=1001，我方 USER nobody 不在此 group。加 `group_add: ["1001"]` 到 api/scheduler/worker/db-migrate。

### 7.7 migration 000005 `extension "uuid-ossp" is not available`

migration 內 declarative 寫了 `CREATE EXTENSION uuid-ossp` 但實際 codebase 沒呼叫 `uuid_generate_v4()`，MIS PG 也沒裝。**直接從 migration 刪除這行**（用 GENERATED ALWAYS AS IDENTITY 取代 UUID）。

### 7.8 migration 000008 `extension "pg_trgm" is not available`

不像 uuid-ossp，pg_trgm 是真的有用（14 個 GIN trigram 索引加速 ILIKE）。**請 MIS 裝**：

```sql
\c set_usc
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS pgcrypto;   -- 順手裝
```

### 7.9 KeyDB cluster mode `ERR SELECT is not allowed in cluster mode`

```
keydb producer ping: ERR SELECT is not allowed in cluster mode
```

go-redis 在 `DB > 0` 時會 issue `SELECT n` 切換 DB；KeyDB cluster mode 連 `SELECT 0` 都擋。**對策**：

```env
KEYDB_DB_TOKEN=0
KEYDB_DB_MS_TOKEN=0
KEYDB_DB_QUEUE=0
```

不同用途的 key 已透過 prefix 區隔（`jti:` / `session:` / `login_fail:` / `force_logout:` / `preauth:` / `magic_idx:` / `ms_oauth_token:` / `set_usc:tasks`），不會撞名。

### 7.10 ScyllaDB `unsupported protocol response version: 21`

```
scylla connect: unable to discover protocol version: gocql: unsupported protocol response version: 21
```

`21 = 0x15 = TLS Alert ContentType` — server 強制 TLS、client 送明文 CQL，server 回 TLS alert。

對策：`SCYLLA_TLS_ENABLED=true`（不能改 false）+ CA mount 對齊。

### 7.11 ScyllaDB `x509: certificate signed by unknown authority`

CA mount 進去了但 server cert chain 不對齊。臨時 workaround：

```env
SCYLLA_TLS_INSECURE_SKIP_VERIFY=true
```

長期需請 MIS 確認：
- CA pem 是否確實簽發三臺 scylladb-N 的 server cert？
- 是否還有 intermediate CA？
- server cert SAN 是否包含 `scylladb-N.ptc-nec.com.tw`？

> **生產環境 `INSECURE_SKIP_VERIFY=true` 不可長期保留**，會讓 MITM 攻擊變可能。屬於資安退讓，請列入 follow-up 必修。

### 7.12 `Dirty database version N` 卡死

golang-migrate 在跑 migration N 失敗時會把 `schema_migrations` SET (version=N, dirty=true)。下次啟動直接拒絕往下跑。

**清法**：
```sql
-- 退回 N-1 重跑（如果 migration N 真的有改 SQL）
UPDATE schema_migrations SET dirty = false, version = N-1;

-- 或：確認 schema 已實際套用（看 \dt 列表），直接 force 到最新
UPDATE schema_migrations SET dirty = false, version = <max_version>;
```

**這次 deploy 走到後者**：DB 內 89 張表全建好了，schema_migrations 卻被亂操作弄成 version=0。`UPDATE SET version=23, dirty=false` 騙 golang-migrate 認為都套完，`m.Up()` 比 source 沒新東西 → no-op → 過。

### 7.13 `docker compose restart` 不 reload env file

env 變更後用 `restart`，container 還是用建立時的環境變數。必須 `up -d --force-recreate`：

```bash
docker compose --env-file .env.prod -f docker-compose.prod.yml up -d --force-recreate --no-deps api worker
```

### 7.14 schema_migrations 操作要用 RW 不是 RO

`UPDATE` 必須走 6442 (RW)，6443 (RO) 是唯讀。寫成 RO URL 會收到 read-only error。

---

## 8. Migration 修復 SOP

### 8.1 看當前狀態

```bash
# 看 schema_migrations
docker run --rm --network=set-usc_set-usc-network postgres:17-alpine psql \
  "postgres://USER:PASS@postgresql-4.ptc-nec.com.tw:6442/set_usc?sslmode=require" \
  -c "SELECT * FROM schema_migrations;"

# 看實際表清單
docker run --rm --network=set-usc_set-usc-network postgres:17-alpine psql \
  "postgres://USER:PASS@postgresql-4.ptc-nec.com.tw:6442/set_usc?sslmode=require" \
  -c "SELECT table_schema, table_name FROM information_schema.tables WHERE table_schema='public' ORDER BY table_name;"

# 看 migrations source 最後一版
ls /data/set-usc/golang/migrations/ | grep up.sql | sort -V | tail -1
```

### 8.2 決策樹

```
schema_migrations.dirty=true？
├─ Yes → 看是 N
│   ├─ 看實際 DB 表是否已具備 migration N 的內容
│   │   ├─ 是 → UPDATE SET dirty=false, version=N  ← 接受已套用
│   │   └─ 否 → UPDATE SET dirty=false, version=N-1  ← 退回重跑
│   └─ 跑 force-recreate api 看 log 詳細 SQL error
└─ No → schema_migrations.version 跟 source 對得起來嗎？
    ├─ version=最大 → 一切 OK，no-op
    ├─ version=0 但 DB 有大量表 → 「實際已套用但紀錄不一致」
    │   → UPDATE SET version=<max>, dirty=false
    └─ version=N (N>0 且 < max) → migrate 會從 N+1 開始跑剩下的
```

### 8.3 ⚠️ DESTRUCTIVE 操作守則

- 退回 `version=N-1` 前**必須先確認** migration N **沒留下半成品** schema（用 `\dt` 比對）
- 不可 `DROP TABLE schema_migrations` 然後 restart（會讓 migrate 從 0 跑，撞 IF NOT EXISTS 的非 DDL 部分可能炸）
- 任何 destructive UPDATE 前先 `SELECT * FROM schema_migrations` 留個 reference

---

## 9. 跟 MIS 溝通模板

### 9.1 部署前的 MIS 需求清單（首次部署一次性）

```
SET-USC 部署前置 — MIS 協助項目

【資料庫 / Cluster】
  1. PostgreSQL：
     a. set_usc db + set_usc_admin user（含 RW 6442 / RO 6443 連線授權）
     b. 啟用 extension：pg_trgm（必要） + pgcrypto（建議）
     c. 確認 AP 主機 IP 在 pg_hba.conf 白名單
  2. ScyllaDB：
     a. keyspace 名稱 set_usc 與帳密
     b. CA pem 純文字（會貼到 AP host 上的 /data/scylladb/certs/ca.pem）
     c. server cert SAN 內是否含三臺 scylladb-N hostname
     d. 是否強制 client TLS，或可走 plaintext
  3. KeyDB：
     a. 是否 cluster-enabled？是否有 password？
     b. CA pem 路徑（mount 到 container 用）
     c. container name 與 docker network 名稱

【網路】
  4. 兩臺 AP 對外開放 tcp/8081 (api) + tcp/8080 (frontend)
  5. AP 主機防火牆放行對下列服務的 outbound：
     - 6442 / 6443 (PG)
     - 9042 (Scylla x3)
     - 內部 docker bridge → keydb-6379 container
  6. 對外 DNS 與 firewall：
     - set-usc.ptc-nec.com.tw → HAProxy VIP
     - 允許 client 段（10.2.x.x 公司辦公網段、VPN 段）到 HAProxy:443

【HAProxy】
  7. haproxy.cfg 加入 backend pool：
       backend set_usc_api
           option forwardfor                # 必須開
           option httpchk GET /healthz
           server ap1-api set-usc-1.ptc-nec.com.tw:8081 check
           server ap2-api set-usc-2.ptc-nec.com.tw:8081 check
       backend set_usc_frontend
           option httpchk GET /healthz
           server ap1-fe set-usc-1.ptc-nec.com.tw:8080 check
           server ap2-fe set-usc-2.ptc-nec.com.tw:8080 check
       frontend fe_https
           bind *:443 ssl crt /usr/local/etc/haproxy/certs/...
           acl is_api path_beg /api/
           use_backend set_usc_api if is_api
           default_backend set_usc_frontend

【寄信】
  8. Microsoft Graph 應用註冊：
     - tenant_id / client_id / client_secret / 寄件者 user_id
     - Application permission（含 admin consent）：
       Mail.Send / Mail.Read / User.Read.All
```

### 9.2 卡點 follow-up 模板

每次卡住盡量湊成「症狀 → 重現指令 → 你的推論 → 請求對方確認/動作」四段，不要只說「不通」。

```
【症狀】
  <實際 error log / curl 結果，貼完整 stdout>

【重現】
  <一條指令讓 MIS 自己跑就重現>

【我們的判斷】
  <推論的 root cause，給對方驗證>

【請求】
  A) 確認是否如我們推論
  B) 若是，貴方協助 <具體動作>
```

---

## 10. Roll-back / 下線

### 10.1 一般下線

```bash
cd /data/set-usc/golang/.docker
docker compose -p set-usc -f docker-compose.prod.yml down
```

`set-usc-network` 是 compose 自建會自動清；`email-proxy-network` external 不受影響；PG / Scylla / KeyDB 全是 MIS 外部 cluster 不受影響。

### 10.2 含 volume 清除（**勿在 prod 跑**）

```bash
docker compose -p set-usc -f docker-compose.prod.yml down -v
```

但本專案 compose 內沒宣告 volume（PG 等都是外部），此指令對 prod 等同 down。

### 10.3 緊急 rollback 到上一版

```bash
cd /data/set-usc
git log --oneline -5    # 看上一版 commit
git checkout <prev-commit>
cd golang/.docker
# 排程主機 (AP01) 要加 --profile scheduler，否則 scheduler 不在 active service set，
# compose 不會 recreate 它 → 會留著跑舊 image。另一臺 (AP02) 維持不帶 profile。
docker compose --env-file .env.prod -f docker-compose.prod.yml --profile scheduler up -d --build --force-recreate
```

⚠️ 若上一版有 schema migration 而新版加了 migration，rollback 後可能 schema 比 code 新 — 通常 idempotent 但不保證。**正式環境 migration 必須 forward-only**，rollback 不要跑 down.sql。

---

## 11. Log 解讀指南

### 11.1 正常啟動的標誌

```
"Starting SET-USC API Server..."
"Database migrations applied successfully"
"Database (RW) connected successfully"
"Database (RO) replica registered successfully"
"Admin user created"   ← 首次啟動才有
"API Server listening" port=8080
```

### 11.2 可接受的 warn

| 訊息 | 意義 |
|---|---|
| `ScyllaDB connection failed` | 郵件功能掛，但不擋核心 |
| `MS Graph not configured` | OTP 走 Noop，發不出 2FA 信 |
| `SUPER_ADMIN_EMAIL not set, skipping super admin bootstrap` | 略過 super admin 建立 |

### 11.3 必須立即處理的 fatal

| 訊息 | 對策 |
|---|---|
| `Failed to connect to KeyDB` | §7.6 / §7.9 |
| `Failed to set trusted proxies` | TRUSTED_PROXIES CIDR 格式錯 |
| `Failed to connect to database` | §7.4 連線網路 |
| `Failed to build KeyDB client` | §7.6 cert permission |

### 11.4 看 healthcheck client_ip 推斷誰在打

```
client_ip=10.2.3.32  → HAProxy host（外部健康檢查打進來，正常）
client_ip=172.17.0.1 → docker default bridge gateway（內部 healthcheck）
client_ip=::1        → container 本身 wget healthcheck
client_ip=<真實 user IP> → TRUSTED_PROXIES 生效中
```

---

## 12. 重啟與 env reload 的差異

| 指令 | 重啟 container | reload .env | reload code | 使用時機 |
|---|---|---|---|---|
| `restart api` | ✅ | ❌ | ❌ | 純 app 異常重啟 |
| `up -d` | 必要時 | 視差異 | 必要時 | 一般部署 |
| `up -d --force-recreate` | ✅ | ✅ | ❌（除非加 --build）| **改 env 後** |
| `up -d --build` | ✅（image 變了才會） | ✅ | ✅ | code 變更 |
| `up -d --force-recreate --build` | ✅ | ✅ | ✅ | 完整重新部署 |

> 改 `.env.prod` 任何欄位後必須 `--force-recreate`，否則 container 還用舊環境。這是我們這次踩過 3 次的坑。

---

## 附錄：完整 .env.prod 必填欄位 dependency 圖

```
ADMIN_EMAIL ─────────── 必填，否則 ensureAdminUser skip
ADMIN_PASSWORD ──────── 必填，明文，部署完從後臺改
SUPER_ADMIN_EMAIL ───── 選填，運維專用信箱
PASETO_SYMMETRIC_KEY ── 必填，openssl rand -hex 32（兩臺 AP 同組）
ENCRYPTION_KEY ──────── 必填，openssl rand -base64 32 | head -c 32
TWO_FA_HMAC_SECRET ──── 必填，openssl rand -hex 32（與 ENCRYPTION_KEY 分開）

POSTGRES_* ─────────── MIS 提供
SCYLLA_* ───────────── MIS 提供 + CA pem 寫進 host
KEYDB_* ────────────── MIS 提供，三個 DB 都 = 0（cluster mode workaround）

TRUSTED_PROXIES=172.16.0.0/12,10.0.0.0/8
TWO_FA_MAGIC_CALLBACK_URL=https://<frontend domain>/auth/magic-callback
CORS_ALLOWED_ORIGINS=https://<frontend domain>

MS_GRAPH_* ─────────── 待 MIS；未到位 → TWO_FA_ENABLED=false bootstrap
SFTP_* ─────────────── 待 MIS；未到位 → cron warn，不影響核心
CTI_IP_ALLOWLIST ────── 3CX 整合時填，留空 = fail-closed
```

---

*本文件依據 commits fba94a5 ~ 954f47e 的部署實戰整理。任何新踩到的坑，請補進 §7「已知坑」並更新版本號。*
