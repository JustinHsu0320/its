# OSS 技師端 App（Vue 3 + Capacitor）

> **OSS** = Operation Support System（專案原名 ITS）。
> 技師 / 接收任務者（廠商工程師，`itsPost='3'`）的**接案與完工回報**行動應用。
> 可打包成 **iOS / Android** 原生 App，亦保留 **Web** 版。

由原型 **`its/app-redesign`**（純 HTML/CSS/JS）生產化而成：設計系統、欄位與操作流程 **1:1 保留**，
改以 **Vue 3 + Vite + TypeScript + Pinia + Tailwind** 重寫，並**改接新系統 Go API**。
工程規範遵循團隊前端 skill：`set-usc/vue/.skills/AGENT_SKILL_FRONTEND.md`，
並複用 `its/vue-console`（管理後台）的同源基礎建設（`lib/api.ts` HTTP client、authStore 模式、設計 token）。

- **API 契約**：`its/golang/.doc/oss-api.postman_collection.json`（base `http://localhost:8080/api/v1`）
- **語言**：全程繁體中文（台灣，`s2tw`）
- **品牌**：品牌藍 `#0081ff`、Noto Sans TC，與技師端原型 / 管理後台一致

---

## 螢幕寬度（6.7 吋手機）

App 內容框 **`max-width: 430px`**（≈ iPhone 15 Pro Max 等 6.7 吋手機的邏輯寬度），
定義於 `tailwind.config.js` 的 `maxWidth.phone` 與 `src/assets/css/main.css` 的 `.app-frame`：

- **Web / 桌機**：置中顯示、上限 430px（外加圓角與陰影，模擬手機）。
- **原生 App / 窄螢幕（≤460px）**：滿版，並以 `env(safe-area-inset-*)` 處理瀏海與 Home Indicator。

---

## 技術堆疊

| 面向 | 選型 |
|---|---|
| 框架 | Vue 3（`<script setup lang="ts">` + Composition API） |
| 建置 | Vite 7 + TypeScript（strict） |
| 狀態 | Pinia（actions-only，§5.2） |
| 樣式 | Tailwind 3（無 UI library）+ 設計 token CSS variables |
| 路由 | Vue Router（懶載入 + 導航守衛，§6） |
| 原生封裝 | **Capacitor 6**（iOS / Android） |
| 安全 | Access Token 存記憶體、Refresh Token 存 localStorage；DOMPurify；CSP（§5.2 / §8 / §11） |

---

## 畫面與操作流程（技師完整角色）

```
登入 ─▶ 首頁（待辦：待接受/已接受/處理中/費用確認/已駁回/超時）
        ├▶ 工單（狀態分頁 + 搜尋 + 篩選）
        │     └▶ 工單詳情（步驟進度 / 基本資訊 / 派工資訊 / 流轉歷史 + 新增評論）
        │           ├▶ 待接受 → 接單 / 請求轉派
        │           ├▶ 已接受 → 開始作業
        │           ├▶ 處理中 → 完工回報 / 新增評論
        │           ├▶ 已駁回 → 重新回報（補件）
        │           ├▶ 費用確認(8.5) → 同意 / 拒絕修改費用
        │           └▶ 派工詳情（SLA 時效 + 費用小計 + 回執及配件費用）
        │                 └▶ 完工回報（服務/故障/處理/完工狀態 + 內容 + 附件 + 簽名 + 費用明細）
        │                 └▶ 廠商資訊（時效 / SLA / 聯絡人）
        └▶ 我的（個人資料 / 變更密碼 / 登出）
```

### 改接新系統 API — 工作流端點（SPEC §10.2）

| 動作 | 新 Go API | 狀態 |
|---|---|---|
| 登入 / 我的 | `POST /auth/login`、`GET /auth/me` | — |
| 工單列表 / 單筆 | `GET /its-biz-job?state=&q=&order=createTime.desc`、`GET /its-biz-job/{id}` | — |
| 接單 | `POST /its-biz-job/{id}/accept` | 3 → 4 |
| 請求轉派 / 拒接 | `POST /its-biz-job/{id}/reject` | 3 → 2 |
| 開始作業 | `POST /its-biz-job/{id}/report` | 4 → 5 |
| 完工回報（建回執 + 費用） | `POST /its-biz-job/{id}/settle` | 5 → 6 |
| 新增評論 | `POST /its-biz-circulation` | — |
| 同意修改費用(8.5) | `PUT /its-biz-job/{id}`（§10.3 暫行） | 8.5 → 6 |
| 費用主檔 / 廠商 | `GET /its-mst-charge`、`GET /ssp-mst-assets-maker` | — |

> 結算彙總：`partscharge`=Σ(配件+其它)、`servicecharge`=Σ(服務)、`totalpay`=Σ(qty×price−discount)。
> §10.3 待擴充（已於程式碼標示）：subjob 級「開始」時間戳、8.5 chargeconfirm 子流程、SLA 時間計算。

---

## 開發

```bash
cd its/vue-app
npm install          # 安裝相依（含 Capacitor）
npm run dev          # 開發伺服器 http://localhost:5183
npm run build        # 型別檢查 + 產生 dist/
npm run type-check   # 僅型別檢查
```

### 連線模式（`.env`）

```bash
VITE_API_BASE_URL=/api/v1   # 開發時由 Vite proxy 轉發到 localhost:8080
VITE_USE_MOCK=true          # true=離線示範（內建模擬資料）；false=打真實 Go API
```

- `VITE_USE_MOCK=true`（預設）：任意帳密即可登入，資料來自 `src/api/mock`（種子取自原型）。
- **正式連線**：設 `VITE_USE_MOCK=false`。**原生 App 沒有 Vite proxy**，故 `VITE_API_BASE_URL`
  必須是絕對網址（例 `https://api.oss.example/api/v1`），且後端 CORS 需允許
  `capacitor://localhost`（iOS）與 `https://localhost`（Android）。

---

## 打包成 iOS / Android App（Capacitor）

### 前置需求
- **共用**：Node ≥ 20、已 `npm install`
- **iOS**：macOS + Xcode + CocoaPods（`sudo gem install cocoapods`）
- **Android**：Android Studio + JDK 17（含 Android SDK / Platform Tools）

### 步驟

```bash
# 1) 先產生 web 資產（Capacitor 讀取 dist/，見 capacitor.config.ts 的 webDir）
npm run build

# 2) 首次：加入原生平台（會建立 ios/ 與 android/ 專案資料夾）
npx cap add ios
npx cap add android

# 3) 將最新 dist/ 同步進原生專案（每次改完前端都要做）
npx cap sync

# 4) 開啟原生 IDE 進行簽章與執行 / 上架
npx cap open ios        # → Xcode：選模擬器或實機 ▶ Run
npx cap open android    # → Android Studio：選裝置 ▶ Run
```

便捷指令（已寫在 `package.json`）：

```bash
npm run cap:sync      # build + cap sync（iOS+Android）
npm run cap:ios       # build + sync ios + open ios
npm run cap:android   # build + sync android + open android
```

### 設定重點（`capacitor.config.ts`）
- `appId`：`example.oss.tech`（上架前請改為貴司反向網域，如 `tw.com.necsl.oss.tech`）
- `appName`：`OSS 技師端`、`webDir`：`dist`、`backgroundColor`：`#0081ff`
- 本機即時重載（手機與電腦同網段）可開啟 `server.url` 註解，指向 `http://<電腦IP>:5183`

### 原生能力說明
- **拍照 / 附件**：目前以 `<input type="file" accept="image/*" capture>` 實作，於原生 WebView
  會喚起系統相機 / 相簿，無需額外外掛即可運作。若要更佳體驗，可加裝 `@capacitor/camera`
  並在 `ReportView.vue` 的 `pickPhoto()` 改呼叫 `Camera.getPhoto()`。
- 已預載 `@capacitor/app`（返回鍵）、`@capacitor/status-bar`、`@capacitor/haptics`（觸覺回饋），
  可依需求於進入點啟用。

---

## 專案結構

```
its/vue-app/
├── capacitor.config.ts        # Capacitor 設定（appId / webDir=dist）
├── index.html                 # 行動端 viewport（禁縮放、viewport-fit=cover）
├── tailwind.config.js         # 設計 token（品牌藍 + maxWidth.phone=430px）
├── src/
│   ├── assets/css/main.css    # 設計系統（移植自 app-redesign/styles.css）
│   ├── lib/api.ts             # HTTP client（複用自 set-usc / vue-console）
│   ├── api/
│   │   ├── modules/{job,master}.ts   # 真實 API（mock/真實切換）
│   │   └── mock/{data,index}.ts      # 離線示範資料與工作流引擎
│   ├── constants/dict.ts      # 字典與顯示輔助
│   ├── types/oss.ts           # 型別（its_biz_job / subjob / receipt …）
│   ├── stores/modules/{authStore,techStore}.ts
│   ├── components/            # AppBar / TabBar / StatusTag / StepProgress / Timeline / BottomSheet
│   ├── layouts/TabShell.vue   # 三個 Tab 頁（首頁/工單/我的）共用
│   ├── views/                 # Login / Home / JobList / JobDetail / Dispatch / Report / Maker / Profile / ChangePassword
│   └── router/index.ts
└── README.md
```

---

## 與管理後台的關係

技師端（本專案 `its/vue-app`）與管理後台（`its/vue-console`）共用：
品牌設計語言、`lib/api.ts` HTTP client、PASETO 認證模式、狀態碼（SPEC §10.1）與工作流端點（§10.2）。
兩端形成完整的維修工作流：**門市報修 → 內勤派案（後台）→ 技師接案 / 回報（App）→ 內勤驗收 / 結算（後台）**。
