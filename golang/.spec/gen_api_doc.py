#!/usr/bin/env python3
# 由 routes 與 model 產生兩份文件：
#   1) /tmp/api_appendix.md                         → 附加到 .spec/SPEC.md §11（API 盤點）
#   2) .doc/oss-api.postman_collection.json         → 每隻 API 的 Postman v2.1 集合
# 來源：internal/routes/legacy_entities.go（175 表）+ routes.go（/ware-houses）+ model/*.go（欄位）。
# 全繁體中文（見 CLAUDE.md）。
import re, json, glob, os

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))  # its/golang

# ── 1) 解析 model/*.go：table -> [json 欄位] ──
table_cols = {}
for f in glob.glob(f"{ROOT}/internal/model/*.go"):
    src = open(f, encoding="utf-8").read()
    for sm in re.finditer(r'type (\w+) struct \{(.*?)\n\}', src, re.S):
        name, body = sm.group(1), sm.group(2)
        cols = [c for c in re.findall(r'json:"([^",]+)"', body) if c and c != "-"]
        tn = re.search(r'func \(' + name + r'\) TableName\(\) string \{ return "([^"]+)" \}', src)
        if tn:
            table_cols[tn.group(1)] = cols

# ── 2) 解析 legacy_entities.go ──
def parse_list(mm):
    return [x.strip().strip('"') for x in mm.group(1).split(",") if x.strip()] if mm else []

entries = []
for line in open(f"{ROOT}/internal/routes/legacy_entities.go", encoding="utf-8"):
    m = re.match(r'\s*"(/[a-z0-9-]+)":\s*\{', line)
    if not m:
        continue
    path = m.group(1)
    entries.append(dict(
        path=path, table=path[1:].replace("-", "_"),
        pk=(re.search(r'PKColumn:\s*"([^"]*)"', line) or [None, "id"])[1] if re.search(r'PKColumn:\s*"([^"]*)"', line) else "id",
        pktype=(re.search(r'PKType:\s*"([^"]*)"', line).group(1) if re.search(r'PKType:\s*"([^"]*)"', line) else "string"),
        readonly=bool(re.search(r'ReadOnly:\s*true', line)),
        search=parse_list(re.search(r'SearchFields:\s*\[\]string\{([^}]*)\}', line)),
        exact=parse_list(re.search(r'ExactFilters:\s*\[\]string\{([^}]*)\}', line)),
    ))
# /ware-houses（手工註冊於 routes.go）
entries.append(dict(path="/ware-houses", table="its_mst_ware_house", pk="id", pktype="int",
                    readonly=False, search=["ware_house_code", "ware_house_name", "person", "address"],
                    exact=["business_no"]))

def domain(t):
    for pre, label in [("its_biz", "ITS 業務"), ("its_mst", "ITS 主檔"), ("ssp_biz", "SSP 業務"),
                       ("ssp_mst", "SSP 主檔"), ("srm_biz", "SRM 業務"), ("srm_mst", "SRM 主檔"),
                       ("frc", "FRC")]:
        if t.startswith(pre):
            return label
    return "其他"

ORDER = ["ITS 業務", "ITS 主檔", "SSP 業務", "SSP 主檔", "SRM 業務", "SRM 主檔", "FRC", "其他"]
groups = {g: [] for g in ORDER}
for e in entries:
    groups[domain(e["table"])].append(e)
for g in groups:
    groups[g].sort(key=lambda e: e["table"])

n_total = len(entries)
n_rw = sum(1 for e in entries if not e["readonly"])
n_ro = n_total - n_rw

# ── 3) Markdown 附錄 ──
md = []
md.append("\n---\n\n## 11. API 盤點附錄（每張表路徑 + 讀寫權限）\n")
md.append("> 由 `internal/routes/legacy_entities.go` + `routes.go` 自動產生（生成器 `.spec/gen_api_doc.py`）。")
md.append("> 對應 Postman 集合：[`.doc/oss-api.postman_collection.json`](../.doc/oss-api.postman_collection.json)。\n")
md.append(f"**統計**：業務表 **{n_total}** 張 —— 可寫（CRUD）**{n_rw}**、唯讀 **{n_ro}**。\n")
md.append("每張表自動具備 Supabase 式查詢：`?page` / `?page_size` / `?order=col.asc|desc` / `?col=`（精確）/ "
          "`?col.ilike=` / `?col.gte=` / `?col.lte=` / `?q=`（跨 SearchFields 多欄 OR）。\n")
md.append("- **CRUD**：`GET /{path}`（列表）、`GET /{path}/:id`（單筆）、`POST /{path}`、`PUT /{path}/:id`、`DELETE /{path}/:id`（軟刪除）。")
md.append("- **唯讀**：僅 `GET` 列表 + 單筆（view / `_his` / `_past` / `log_` / `ftp_`）。\n")

sec = 0
for g in ORDER:
    if not groups[g]:
        continue
    sec += 1
    md.append(f"\n### 11.{sec} {g}（{len(groups[g])} 張）\n")
    md.append("| 資源表 | 路徑 | 讀寫 | 主鍵 | `q` 搜尋欄 | 精確過濾欄（`?欄=值`）|")
    md.append("|---|---|---|---|---|---|")
    for e in groups[g]:
        rw = "唯讀" if e["readonly"] else "CRUD"
        md.append(f"| `{e['table']}` | `{e['path']}` | {rw} | `{e['pk']}` | "
                  f"{', '.join('`'+s+'`' for s in e['search']) or '—'} | "
                  f"{', '.join('`'+x+'`' for x in e['exact']) or '—'} |")

sec += 1
md.append(f"\n### 11.{sec} 系統 / 認證 / RBAC\n")
md.append("| 方法 | 路徑 | 說明 |\n|---|---|---|")
for row in [
    ("POST", "/auth/login", "登入取 access/refresh token（公開）"),
    ("POST", "/auth/refresh", "以 refresh token 換新 access token（公開）"),
    ("DELETE", "/auth/logout", "登出（撤銷 JTI）"),
    ("GET", "/auth/me", "目前登入者身分 + 角色 + 權限"),
    ("PUT", "/auth/change-password", "變更密碼"),
    ("GET", "/users", "使用者列表（需 `users:read`）"),
    ("GET", "/users/:id", "單一使用者"),
    ("POST", "/users", "建立使用者（需 `users:write`）"),
    ("PUT", "/users/:id", "更新使用者"),
    ("DELETE", "/users/:id", "刪除使用者（需 `users:delete`）"),
    ("GET", "/roles", "角色列表（需 `roles:read`）"),
    ("GET", "/permissions", "權限列表（需 `permissions:read`）"),
]:
    md.append(f"| {row[0]} | `{row[1]}` | {row[2]} |")

sec += 1
md.append(f"\n### 11.{sec} 工單 `its_biz_job` 非 CRUD 工作流（疊在 Generic CRUD 之上）\n")
md.append("| 方法 | 路徑 | 動作 | 狀態轉移 |\n|---|---|---|---|")
for row in [
    ("POST", "/its-biz-job/:id/assign", "派工", "{新建/2/3/6} → 3"),
    ("POST", "/its-biz-job/:id/accept", "接受", "3 → 4"),
    ("POST", "/its-biz-job/:id/reject", "拒接", "3 → 2"),
    ("POST", "/its-biz-job/:id/report", "完工回報", "4 → 5"),
    ("POST", "/its-biz-job/:id/settle", "結算", "5 → 6"),
    ("POST", "/its-biz-job/:id/circulation", "簽核（approve/reject）", "{6,7} → 9 / 8"),
    ("GET", "/its-biz-job/:id/circulations?jobcode=", "流轉軌跡", "—"),
]:
    md.append(f"| {row[0]} | `{row[1]}` | {row[2]} | {row[3]} |")

open("/tmp/api_appendix.md", "w", encoding="utf-8").write("\n".join(md) + "\n")

# ── 4) Postman v2.1 集合 ──
BASE = "{{baseUrl}}"

def url_obj(path, query=None):
    segs = [s for s in path.split("/") if s]
    o = {"raw": BASE + path + (("?" + "&".join(f"{q['key']}={q['value']}" for q in query)) if query else ""),
         "host": [BASE], "path": segs}
    if query:
        o["query"] = query
    var = [{"key": s[1:], "value": ""} for s in segs if s.startswith(":")]
    if var:
        o["variable"] = var
    return o

def body_template(table, skip_pk=True):
    cols = table_cols.get(table, [])
    skip = {"deleted_at", "create_time", "create_by", "update_time", "update_by"}
    if skip_pk:
        skip |= {"id"}
    obj = {c: "" for c in cols if c not in skip}
    return obj

def req(name, method, path, query=None, body=None, noauth=False, test=None, desc=None):
    r = {"method": method, "header": [], "url": url_obj(path, query)}
    if desc:
        r["description"] = desc
    if body is not None:
        r["header"].append({"key": "Content-Type", "value": "application/json"})
        r["body"] = {"mode": "raw", "raw": json.dumps(body, ensure_ascii=False, indent=2),
                     "options": {"raw": {"language": "json"}}}
    if noauth:
        r["auth"] = {"type": "noauth"}
    item = {"name": name, "request": r}
    if test:
        item["event"] = [{"listen": "test", "script": {"type": "text/javascript", "exec": test}}]
    return item

LIST_QUERY = [
    {"key": "page", "value": "1"},
    {"key": "page_size", "value": "20"},
    {"key": "order", "value": "", "disabled": True},
    {"key": "q", "value": "", "disabled": True},
]

def table_folder(e):
    items = []
    # 列表查詢：附上該表的搜尋/過濾欄當作 disabled 範例
    q = list(LIST_QUERY)
    for s in e["search"][:2]:
        q.append({"key": f"{s}.ilike", "value": "", "disabled": True})
    for x in e["exact"][:3]:
        q.append({"key": x, "value": "", "disabled": True})
    items.append(req(f"列表 GET {e['path']}", "GET", e["path"], query=q,
                     desc=f"分頁查詢 {e['table']}；可加 ?{'/'.join(e['exact'][:2]) or 'col'}=、?col.ilike=、?q="))
    items.append(req(f"單筆 GET {e['path']}/:id", "GET", e["path"] + "/:id",
                     desc=f"以 {e['pk']} 取單筆"))
    if not e["readonly"]:
        items.append(req("建立 POST", "POST", e["path"], body=body_template(e["table"]),
                         desc="建立（id 由後端產生；欄位範本取自 model）"))
        items.append(req("更新 PUT /:id", "PUT", e["path"] + "/:id", body=body_template(e["table"], skip_pk=False)))
        items.append(req("刪除 DELETE /:id", "DELETE", e["path"] + "/:id", desc="軟刪除（deleted_at）"))
    return {"name": f"{e['table']}  ({'唯讀' if e['readonly'] else 'CRUD'})", "item": items}

# 認證 folder
login_test = [
    "var j = pm.response.json();",
    "if (j && j.data && j.data.access_token) {",
    "  pm.collectionVariables.set('token', j.data.access_token);",
    "  if (j.data.refresh_token) pm.collectionVariables.set('refreshToken', j.data.refresh_token);",
    "  console.log('token set');",
    "}",
]
auth_folder = {"name": "00 認證 Auth", "item": [
    req("登入 login", "POST", "/auth/login",
        body={"email": "{{adminEmail}}", "password": "{{adminPassword}}"}, noauth=True, test=login_test,
        desc="成功後自動把 access_token 寫入集合變數 {{token}}"),
    req("換 token refresh", "POST", "/auth/refresh", body={"refresh_token": "{{refreshToken}}"}, noauth=True),
    req("我的身分 me", "GET", "/auth/me"),
    req("變更密碼 change-password", "PUT", "/auth/change-password",
        body={"old_password": "", "new_password": ""}),
    req("登出 logout", "DELETE", "/auth/logout"),
]}
rbac_folder = {"name": "01 使用者 / RBAC", "item": [
    req("使用者列表", "GET", "/users", query=[{"key": "page", "value": "1"}, {"key": "page_size", "value": "20"}, {"key": "q", "value": "", "disabled": True}]),
    req("使用者單筆", "GET", "/users/:id"),
    req("建立使用者", "POST", "/users", body={"email": "", "password": "", "display_name": "", "is_active": True}),
    req("更新使用者", "PUT", "/users/:id", body={"display_name": "", "is_active": True}),
    req("刪除使用者", "DELETE", "/users/:id"),
    req("角色列表", "GET", "/roles"),
    req("權限列表", "GET", "/permissions"),
]}
wf_folder = {"name": "02 工單工作流 its_biz_job", "item": [
    req("派工 assign", "POST", "/its-biz-job/:id/assign", body={"engineer": "", "makercode": "", "content": ""}),
    req("接受 accept", "POST", "/its-biz-job/:id/accept", body={"content": ""}),
    req("拒接 reject", "POST", "/its-biz-job/:id/reject", body={"reason": ""}),
    req("完工回報 report", "POST", "/its-biz-job/:id/report",
        body={"completestate": "1", "engineer": "", "content": "", "partscharge": 0, "servicecharge": 0, "discount": 0}),
    req("結算 settle", "POST", "/its-biz-job/:id/settle",
        body={"completestate": "1", "content": "", "charges": [{"chargetype": "1", "chargecode": "", "chargename": "", "chargeclass": "", "quantity": 1, "price": 0, "discount": 0}]}),
    req("簽核 circulation", "POST", "/its-biz-job/:id/circulation", body={"decision": "approve", "content": ""}),
    req("流轉軌跡 circulations", "GET", "/its-biz-job/:id/circulations", query=[{"key": "jobcode", "value": ""}]),
]}

DOM_FOLDER_NO = {"ITS 業務": "10", "ITS 主檔": "11", "SSP 業務": "12", "SSP 主檔": "13",
                 "SRM 業務": "14", "SRM 主檔": "15", "FRC": "16", "其他": "17"}
dom_folders = []
for g in ORDER:
    if not groups[g]:
        continue
    dom_folders.append({"name": f"{DOM_FOLDER_NO[g]} {g}（{len(groups[g])}）",
                        "item": [table_folder(e) for e in groups[g]]})

collection = {
    "info": {
        "name": "OSS Backend API",
        "description": f"OSS Go 後端全 API（{n_total} 張表 Generic CRUD + 認證/RBAC + 工單工作流）。"
                       "先跑「00 認證 / 登入」取得 token（自動寫入 {{token}}），其餘請求即帶 Bearer。",
        "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
    },
    "auth": {"type": "bearer", "bearer": [{"key": "token", "value": "{{token}}", "type": "string"}]},
    "variable": [
        {"key": "baseUrl", "value": "http://localhost:8080/api/v1"},
        {"key": "adminEmail", "value": "admin@oss.example"},
        {"key": "adminPassword", "value": "admin12345"},
        {"key": "token", "value": ""},
        {"key": "refreshToken", "value": ""},
    ],
    "item": [auth_folder, rbac_folder, wf_folder] + dom_folders,
}

out_path = f"{ROOT}/.doc/oss-api.postman_collection.json"
open(out_path, "w", encoding="utf-8").write(json.dumps(collection, ensure_ascii=False, indent=2) + "\n")

# 統計
def count_reqs(node):
    if "request" in node:
        return 1
    return sum(count_reqs(c) for c in node.get("item", []))
n_req = sum(count_reqs(f) for f in collection["item"])
print(f"tables={n_total} (rw={n_rw} ro={n_ro})  postman_requests={n_req}")
print(f"appendix -> /tmp/api_appendix.md")
print(f"postman  -> {out_path}")
