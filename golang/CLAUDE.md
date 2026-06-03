# CLAUDE.md — its/golang 開發約定

## 語言：一律繁體中文（台灣）— 不可違反

本程式庫**所有**中文內容一律使用**繁體中文（台灣標準，OpenCC `s2tw`）**，**禁止簡體中文**。
適用範圍：程式碼註解、字串 / 訊息、資料庫欄位與表註解、DBML（`.spec/SPEC.md` §9）、
migration / seed 資料、所有文件（README / SPEC / skills）。

落實方式：

- 舊系統 NECSL-ITS 的 JeecgBoot 實體為**簡體**；任何由其萃取的描述都必須經 OpenCC `s2tw`
  轉繁體後才寫入。產生器 `.spec/legacy_dbml_gen.py` 已內建轉換（需 `pip install opencc`）。
- 例外：`vendor/`（第三方相依）維持原樣、不轉換。
- 驗證：安裝 opencc 後，對非 `vendor/` 檔案以 `s2tw` 轉換應為**冪等**（無變更）。
  > 註：`s2t`（非台灣）會把 `核→覈`、`修→脩` 等正確繁體誤判為可轉，請以 `s2tw` 為準。

## 程式風格

完全比照 `set-usc/golang`（見 `.skills/AGENT_SKILL_BACKEND.md` 等）：
分層 `handler → service → repository → model / dto`、Supabase 式 Generic CRUD、
PASETO + RBAC + audit、三進入點（api / scheduler / worker）。詳見 `.spec/SPEC.md`。
