# OSS 維修管理後台 — Vue 3 管理後台

> **OSS** = Operation Support System（專案原名 ITS）。內勤 / 管理者端：維修進度 · 派案 · 驗收 · 簽核 · 結算。

以 **Vue 3 + Vite + TypeScript + Pinia + Tailwind** 將 `its/admin-redesign` 的 HTML/CSS 原型
**生產化**為可對接後端的管理後台。工程架構與可複用元件取自團隊參考專案 `set-usc/vue`，
並遵循其 `.skills/AGENT_SKILL_FRONTEND.md` 規範；視覺語言（品牌藍 `#0081ff`、Noto Sans TC、
工單狀態色票）沿用 `its/admin-redesign`。

- **設計來源**：`its/admin-redesign`（HTML/CSS 框架；品牌藍、KPI 看板、抽屜、Modal、狀態色票）
- **工程參考**：`set-usc/vue`（複用其 `lib/api.ts`、`DataTable`、`Pagination`、版面外框、Auth/Idle、`exportXlsx`…）
- **規範**：`set-usc/vue/.skills/AGENT_SKILL_FRONTEND.md`（`<script setup lang="ts">`、Pinia actions-only、Token 存記憶體、無 `any`…）
- **API 契約**：`its/golang/.doc/oss-api.postman_collection.json`（baseUrl `…/api/v1`）

---

## 快速開始

```bash
cd its/vue-console
npm install          # 已隨專案附帶 node_modules（與 set-usc/vue 相同相依）
npm run dev          # http://localhost:5173
npm run type-check   # vue-tsc 嚴格型別檢查（零錯誤）
npm run build        # 生產建置（type-check + vite build）
```

### 兩種執行模式（由 `.env` 的 `VITE_USE_MOCK` 切換）

| 模式 | 設定 | 說明 |
|---|---|---|
| **離線示範**（預設） | `VITE_USE_MOCK=true` | 任意帳密即可登入；資料為內建模擬（種子取自 admin-redesign 原型，12 張工單涵蓋全生命週期）。無需後端即可完整操作。 |
| **對接後端** | `VITE_USE_MOCK=false` | 直接打 OSS Go API。`vite.config.ts` 已將 `/api` proxy 至 `localhost:8080`。登入 `admin@oss.example` / `admin12345`。 |

---

## 涵蓋畫面（內勤 / 管理者）

| 路由 | 畫面 | 重點 |
|---|---|---|
| `/` | **維修進度看板** | KPI（待派案/處理中/待驗收/待結算/已結算/超時）、狀態分布、SLA 達成率甜甜圈（ApexCharts）、廠商工作量、待派案·待驗收待辦 |
| `/work-orders` | **工單管理** | 篩選（狀態/優先級/廠商/關鍵字）+ 表格 + 分頁 + 匯出；派工/詳情；狀態色票、SLA |
| — | **工單詳情抽屜** | 基本資訊 / 派工資訊（SLA 達標·超時）/ 回執及費用 / 流轉軌跡時間軸 + 動作 + 評論 |
| — | **派案 Modal** | 選處理類型/廠商/工程師 → 依廠商 SLA＋優先級**自動帶出**預計接單/開工/完工時間 |
| `/acceptance` | **驗收簽核** | 完工工單回執費用審批：通過(→9) / 駁回(→8)；單筆 + 批量 |
| `/settlement` | **結算** | 已審批工單財務結算(9→10)；單筆 + 批量；已結算清單 |
| `/assign-rules` | **派案規則** | 自動派工規則（門市 × 處理類型 → 廠商）；以複用的 `DataTable` 呈現（admin only） |
| `/masters` | **廠商 / 費用主檔** | 廠商 SLA/聯絡人、費用主檔 |

工單表格的完整篩選與 40+ 欄位依舊系統 **1:1 保留**於後端（`its_biz_job_view`）；前端呈現核心欄位。

---

## 工單狀態（SPEC §10.1）

`1 待派案` → `3 待接受`(派工) → `4 已接受` → `5 處理中` → `6 已完工`(待驗收)
→ `9 待結算`(簽核通過) / `8 已駁回` / `8.5 費用確認` → `10 已結算` → `99 已作廢`

---

## API 對映（`src/api/modules/`）

### 讀取（Supabase 式 Generic CRUD）

| 用途 | 端點 | 資料表 |
|---|---|---|
| 工單查詢/看板 | `GET /its-biz-job-view?state=&q=&order=createTime.desc&page=` | `its_biz_job_view` |
| 工單單筆 | `GET /its-biz-job/{id}` | `its_biz_job` |
| 流轉軌跡 | `GET /its-biz-job/{id}/circulations` | `its_biz_circulation` |
| 廠商 / 工程師 / 費用 | `GET /ssp-mst-assets-maker`、`/its-mst-user`、`/its-mst-charge` | 對應主檔 |
| 派案規則 | `GET/POST/PUT/DELETE /its-biz-assign` | `its_biz_assign` |

### 工單工作流（非 CRUD，SPEC §10.2）

| 動作 | 端點 | 狀態 |
|---|---|---|
| 派案 | `POST /its-biz-job/{id}/assign` `{makercode,engineer,content}` | {新建,2,3,6}→3 |
| 接受 / 拒接 | `POST …/accept` `{content}` ／ `…/reject` `{reason}` | 3→4 ／ 3→2 |
| 完工回報 / 結算建單 | `POST …/report` ／ `…/settle`（含 charges） | 4→5 ／ 5→6 |
| 驗收簽核 | `POST …/circulation` `{decision:"approve"\|"reject", content}` | {6,7}→9 ／ →8 |

> **§10.3 待擴充**：財務結算 9→10 目前以 Generic CRUD（`PUT /its-biz-job/{id}` 更新 state）暫接，
> 待後端補財務節點端點。8.5 費用確認子流程、subjob 級狀態機、SLA 計算同見 SPEC §10.3。

---

## 目錄結構

```
src/
├── api/
│   ├── modules/{job,master}.ts   # API 模組（依 VITE_USE_MOCK 切換 真實 / 模擬）
│   └── mock/{data,index}.ts       # 離線模擬引擎（重現工作流狀態機）
├── components/
│   ├── ui/{DataTable,Pagination,PageHeader}.vue   # ← 複用自 set-usc/vue
│   ├── layout/{AppSidebar,AppHeader}.vue
│   └── work-order/                # StatusTag / WorkOrderTable / WorkOrderDrawer / DispatchModal / ActionModal / WorkOrderPanels
├── composables/useIdleTimeout.ts  # ← 複用
├── constants/dict.ts              # 字典 + 顯示輔助（狀態色票、金額、SLA）
├── layouts/MainLayout.vue
├── lib/api.ts                     # ← 複用：HTTP client（Token 記憶體、401 自動 refresh）
├── router/index.ts                # 懶載入 + 導航守衛（角色）
├── stores/modules/{authStore,jobStore}.ts
├── types/oss.ts
├── utils/{sanitize,mask,exportXlsx}.ts   # ← 複用
└── views/                         # Login / Dashboard / WorkOrderList / Acceptance / Settlement / AssignRules / Masters / ChangePassword
```

---

## 與規範 / 原型的對應

- **AGENT_SKILL_FRONTEND**：全面 `<script setup lang="ts">` + Composition API；Pinia 僅以 actions 變更狀態；
  Access Token 僅存記憶體（`lib/api.ts` 閉包）、Refresh Token 在 localStorage；401 自動續期；
  閒置 30 分鐘自動登出；路由守衛 + 角色；嚴格 TS（`noUnusedLocals` / `noUncheckedIndexedAccess`，零 `any`）；
  匯入 `dompurify` / a11y 語義標籤。
- **admin-redesign**：品牌藍 `#0081ff`、Noto Sans TC、KPI 卡、狀態色票（`.st-*`/`.pr-*`）、抽屜、Modal、
  派案自動 SLA、看板版位皆對齊原型。
- **set-usc/vue**：直接複用 `lib/api.ts`、`DataTable`（TanStack）、`Pagination`、`exportXlsx`、
  `useIdleTimeout`、`sanitize`/`mask` 及版面外框/守衛模式。
```
