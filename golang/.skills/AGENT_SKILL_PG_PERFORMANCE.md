# PostgreSQL 效能調校 Agent Skill

> **版本**：1.0.0
> **最後更新**：2026-04-07
> **適用範圍**：PostgreSQL Cluster 環境下的效能調校與最佳實踐
> **參考文件**：Postgresql_Cluster_說明.pdf - 第 7 章 效能調校

---

## 目錄

1. [MVCC 機制與效能影響](#1-mvcc-機制與效能影響)
2. [Autovacuum 調校](#2-autovacuum-調校)
3. [Index 策略](#3-index-策略)
4. [Concurrent Index](#4-concurrent-index)
5. [查詢策略與 Join 選擇](#5-查詢策略與-join-選擇)
6. [大型 Table 效能規範](#6-大型-table-效能規範)
7. [Connection Pool 搭配要點](#7-connection-pool-搭配要點)
8. [讀寫分離注意事項](#8-讀寫分離注意事項)

---

## 1. MVCC 機制與效能影響

### 1.1 核心概念

PostgreSQL 使用 MVCC (Multi-Version Concurrency Control)，資料更新時**不覆蓋原資料**，而是產生新版本：

```sql
UPDATE users SET name='Bob' WHERE id=1;

-- 舊資料 (dead tuple) 與新資料 (alive tuple) 同時存在
-- id | name  | status
-- 1  | Alice | dead
-- 1  | Bob   | alive
```

### 1.2 效能影響

- **優點**：讀取不會被寫入的鎖阻擋，避免 lock contention
- **代價**：舊資料（dead tuples）不會馬上刪除，table 會膨脹（table bloat），拖慢整體效能
- **關鍵**：必須依賴 Autovacuum 清理 dead tuples 並更新查詢統計

### 1.3 開發規範

- 避免在高頻寫入的 table 上進行不必要的 UPDATE（每次 UPDATE 都會產生 dead tuple）
- 批次更新大量資料時，務必確認 autovacuum 設定是否足以因應
- 監控 `pg_stat_user_tables` 中的 `n_dead_tup` 欄位，掌握 dead tuple 累積情況

```sql
-- 監控 dead tuples
SELECT relname, n_live_tup, n_dead_tup,
       ROUND(n_dead_tup::numeric / GREATEST(n_live_tup, 1) * 100, 2) AS dead_ratio_pct,
       last_autovacuum, last_autoanalyze
FROM pg_stat_user_tables
WHERE n_dead_tup > 10000
ORDER BY n_dead_tup DESC;
```

---

## 2. Autovacuum 調校

### 2.1 Autovacuum 兩大任務

1. **清理 dead tuples**：回收 MVCC 產生的無用舊紀錄所佔空間
2. **更新查詢統計（ANALYZE）**：讓 query planner 選擇最佳查詢策略

### 2.2 問題場景

大筆批次資料寫入後，autovacuum 可能**不會即時觸發**，導致：
- Dead tuples 大量堆積
- 查詢統計過時，query planner 選擇錯誤策略
- 查詢從數秒惡化至數十秒甚至數分鐘

### 2.3 針對個別 Table 調校（必須遵守）

對於資料量超過百萬筆的大型 table，**必須**針對個別 table 設定 autovacuum 參數，而非僅依賴 PG 全域預設值：

```sql
-- 大型 table autovacuum 調校範例（以 2,000 萬筆 rows 的 table 為例）
ALTER TABLE orders SET (
  autovacuum_analyze_scale_factor = 0.02,  -- 約 40 萬筆變動觸發 autoanalyze
  autovacuum_vacuum_scale_factor  = 0.05   -- 約 100 萬筆變動觸發 autovacuum
);
```

### 2.4 參數說明

| 參數 | 預設值 | 建議值（大型 table） | 說明 |
|------|--------|---------------------|------|
| `autovacuum_analyze_scale_factor` | 0.1 | 0.02 | 變動比例超過此值觸發 analyze |
| `autovacuum_vacuum_scale_factor` | 0.2 | 0.05 | 變動比例超過此值觸發 vacuum |

### 2.5 調校規範

- **大型 table（> 100 萬筆）**：必須個別設定 `autovacuum_analyze_scale_factor` 和 `autovacuum_vacuum_scale_factor`
- **中型 table（10 萬 ~ 100 萬）**：建議評估是否需要調整
- **小型 table（< 10 萬）**：使用全域預設即可
- 批次寫入完成後，如需立即生效，可手動執行 `ANALYZE`：

```sql
-- 手動觸發 analyze（不鎖表）
ANALYZE orders;
ANALYZE order_items;
```

---

## 3. Index 策略

### 3.1 核心問題：避免 Full Table Scan

在絕大多數效能案例中，瓶頸來自 **full table scan**。傳統做法是在常用欄位建立 index，但在百萬至千萬筆資料的 table 上，仍可能發生 **full index scan**，效能改善有限。

### 3.2 Index 建立原則

```sql
-- 基本 index：依據查詢頻率與條件欄位建立
CREATE INDEX users_created_at_idx       ON public.users (created_at);
CREATE INDEX orders_created_at_idx      ON public.orders (created_at);
CREATE INDEX orders_tenant_id_idx       ON public.orders (tenant_id);
CREATE INDEX order_items_created_at_idx ON public.order_items (created_at);
```

### 3.3 Index 設計規範

- 優先為 WHERE、JOIN、ORDER BY 中頻繁使用的欄位建立 index
- 避免為低選擇性欄位（如 boolean、status 只有 2~3 種值）單獨建立 index
- 考慮使用複合 index（composite index）覆蓋多欄位查詢
- 定期檢查 unused index 並移除，減少寫入開銷

```sql
-- 檢查未使用的 index
SELECT schemaname, relname, indexrelname, idx_scan
FROM pg_stat_user_indexes
WHERE idx_scan = 0
  AND indexrelname NOT LIKE '%_pkey'
ORDER BY pg_relation_size(indexrelid) DESC;
```

---

## 4. Concurrent Index

### 4.1 為什麼需要 Concurrent Index

一般的 `CREATE INDEX` 會對 table 加鎖，導致：
- 寫入變慢
- 建立 index 期間更新 index 時，**阻塞其他查詢**
- 整體效能低落，查詢連線可能逾時

### 4.2 使用 CONCURRENTLY 建立 Index（強制規範）

在**生產環境**中建立 index，**必須**使用 `CONCURRENTLY` 關鍵字：

```sql
-- 正確做法：使用 CONCURRENTLY（不鎖表）
CREATE INDEX CONCURRENTLY IF NOT EXISTS orders_user_id_idx
  ON public.orders (user_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS order_items_order_id_idx
  ON public.order_items (order_id);
```

### 4.3 Concurrent Index 特性

| 面向 | 說明 |
|------|------|
| 優點 | 建立 index 時不阻塞其他查詢與寫入 |
| 缺點 | 建立速度較一般 index 慢 |
| 整體評估 | **利大於弊**，可保證查詢效能不受影響 |

### 4.4 注意事項

- `CREATE INDEX CONCURRENTLY` 不能在 transaction block 中執行
- 如果建立失敗會留下 `INVALID` 狀態的 index，需手動清理：

```sql
-- 檢查失敗的 index
SELECT indexrelid::regclass, indisvalid
FROM pg_index
WHERE NOT indisvalid;

-- 清理失敗的 index
DROP INDEX CONCURRENTLY IF EXISTS <invalid_index_name>;
```

---

## 5. 查詢策略與 Join 選擇

### 5.1 PostgreSQL Join 策略

Autovacuum 執行 ANALYZE 後，query planner 會根據統計資料選擇最佳 Join 策略：

| Join 類型 | 適合情況 | 說明 |
|-----------|---------|------|
| **Nested Loop** | 小資料量 | 內表資料少時效率最高 |
| **Hash Join** | 中型資料量 | 建立 hash table 後進行比對 |
| **Merge Join** | 巨大資料量（已排序為佳，如時間欄位） | 兩邊資料已排序時效率最佳 |

### 5.2 確保統計資料正確

- ANALYZE 是告訴 PG 該 table 有多少筆資料，以選擇最佳策略
- 大筆批次寫入後 autovacuum 可能不會即時觸發，需手動 ANALYZE
- 使用 `EXPLAIN ANALYZE` 驗證查詢計畫是否合理：

```sql
EXPLAIN ANALYZE
SELECT u.id, o.id, i.id
FROM users u
LEFT JOIN orders o ON u.id = o.user_id
LEFT JOIN order_items i ON i.order_id = o.id
WHERE u.id IN (2517771, 2517660, 2517778, 2537778, 2527778);
```

### 5.3 開發規範

- 新的查詢上線前，必須用 `EXPLAIN ANALYZE` 確認執行計畫
- 若出現 `Seq Scan` on 大型 table，需評估是否缺少 index 或統計資料過時
- 避免在 WHERE 條件中對 index 欄位做函式運算（會導致 index 失效）

```sql
-- 錯誤：index 失效
SELECT * FROM orders WHERE DATE(created_at) = '2026-04-07';

-- 正確：保持 index 欄位原樣
SELECT * FROM orders
WHERE created_at >= '2026-04-07 00:00:00'
  AND created_at <  '2026-04-08 00:00:00';
```

---

## 6. 大型 Table 效能規範

### 6.1 Schema 設計要點

基於實測經驗（2,000 萬筆以上資料），以下為 schema 設計建議：

```sql
-- 範例 schema（已驗證可承受 2,000 萬筆以上資料）
CREATE TABLE public.users (
    id         BIGINT PRIMARY KEY,
    tenant_id  BIGINT NOT NULL,
    username   VARCHAR(255),
    email      VARCHAR(255),
    status     SMALLINT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    payload    TEXT
);

CREATE TABLE public.orders (
    id          BIGINT PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    tenant_id   BIGINT,
    amount      NUMERIC(18,2),
    currency    CHAR(3),
    status      SMALLINT NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT now(),
    description TEXT,
    padding     TEXT
);

CREATE TABLE public.order_items (
    id         BIGINT PRIMARY KEY,
    order_id   BIGINT NOT NULL,
    product_id BIGINT,
    quantity   INTEGER,
    price      NUMERIC(18,2) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    notes      TEXT
);
```

### 6.2 Foreign Key 使用 NOT VALID

大型 table 建立 FK 時，使用 `NOT VALID` 避免全表掃描驗證：

```sql
ALTER TABLE public.orders
  ADD CONSTRAINT orders_user_fk
  FOREIGN KEY (user_id) REFERENCES public.users(id)
  NOT VALID;

ALTER TABLE public.order_items
  ADD CONSTRAINT items_order_fk
  FOREIGN KEY (order_id) REFERENCES public.orders(id)
  NOT VALID;
```

### 6.3 實測效能參考

在 2,000 萬筆資料基礎上，套用以上所有調校設定後：

| 場景 | 效能 |
|------|------|
| 批次寫入 200 萬筆 | 寫入效能穩定維持 |
| 同時查詢（3 表 JOIN） | 每秒 350~370 次查詢 |
| 每 1 萬筆查詢峰值 | 可達 600 次以上有效查詢 |

---

## 7. Connection Pool 搭配要點

### 7.1 PGBouncer 與效能的關係

- PGBouncer 保護 PostgreSQL 不被過多請求淹沒
- 可設定比資料庫實際連線數更多的 pool size（如 DB 300 連線，PGBouncer 提供 1000 連線）
- PGBouncer 讓請求等候下一個被釋出的 connection，避免資料庫過載

### 7.2 開發規範

- 使用 PGBouncer 時，AP **不需要**自行實作 connection pool
- **必須確保關閉 connection**（即使有 PGBouncer 也要正確釋放）
- 讀寫分離使用不同 PGBouncer pool：
  - 讀取大量資料查詢：可延長連線時間
  - 寫入請求：保持短連線以提高吞吐量

### 7.3 連線端口規範

| 端口 | 用途 | 導向 |
|------|------|------|
| RW Port | 寫入/讀取 | Leader node |
| RO Port | 唯讀查詢 | ReadOnly node（data-async） |

---

## 8. 讀寫分離注意事項

### 8.1 HAProxy 角色

在 PostgreSQL Cluster 架構中，HAProxy 的任務是**導流到正確的 node**（而非一般的 HA failover）：
- 寫入請求 → Leader node
- 唯讀請求 → ReadOnly node

### 8.2 開發規範

- 將查詢依讀寫特性分流：
  - **寫入操作**：INSERT / UPDATE / DELETE → 使用 RW 連線
  - **純讀取操作**：SELECT（報表、列表查詢）→ 使用 RO 連線
- 注意 ReadOnly node 的資料同步延遲（async replication），不適用於需要即時一致性的查詢
- 讀寫分離可將 IO 分散至多個 nodes，是最低限度保證效能的基本做法

---

## 檢查清單

在進行資料庫相關開發時，請確認以下項目：

- [ ] 大型 table（> 100 萬筆）是否已設定個別 autovacuum 參數
- [ ] 生產環境建立 index 是否使用 `CONCURRENTLY`
- [ ] 查詢是否經過 `EXPLAIN ANALYZE` 驗證
- [ ] WHERE 條件是否避免對 index 欄位做函式運算
- [ ] 大型 table 的 FK 是否使用 `NOT VALID`
- [ ] 是否正確使用讀寫分離（RW / RO 分流）
- [ ] AP 是否確實關閉 connection（即使使用 PGBouncer）
- [ ] 批次寫入後是否確認 autovacuum / analyze 已執行
