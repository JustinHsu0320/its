#!/usr/bin/env python3
# 解析 JeecgBoot 實體 (*/entity/*.java) 產生 DBML。
# 規則：
#   - @TableName("t")              → 表名
#   - private <javatype> <field>;  → 欄位（snake_case(field)）
#   - @TableField(exist = false)   → 非欄位，跳過
#   - @TableId                     → 主鍵（或欄位名 == id）
#   - @Dict(dictTable="X", dicCode="Y") → 關聯：thiscol > X.Y
#   - 描述取自 @ApiModelProperty(value="..") 或 /** .. */ 或 @Excel(name="..")
#
# ⚠️ 繁體中文政策：本程式庫一律使用繁體中文（台灣）。舊系統實體為簡體，
#    故所有描述 / 表註解一律經 OpenCC s2tw 轉繁體後才輸出。需先 `pip install opencc`。
import os, re, sys, glob

try:
    import opencc
    _cc = opencc.OpenCC('s2tw')
    def t2t(s):  # 簡→繁（台灣）；空字串原樣回傳
        return _cc.convert(s) if s else s
except Exception:
    print("WARN: 未安裝 opencc，描述將保留原文（可能為簡體）；請 `pip install opencc` 後重跑。", file=sys.stderr)
    def t2t(s):
        return s

ROOT = "/Users/justin/Desktop/anti_projects/its/NECSL-ITS/its_next_backend/jeecg-boot-module-system/src/main/java/org/jeecg/modules"
DOMAINS = ("/its/", "/ssp/", "/srm/", "/frc/")

TYPE_MAP = {
    "String": "varchar", "java.lang.String": "varchar",
    "Date": "datetime", "java.util.Date": "datetime", "java.sql.Date": "date",
    "java.sql.Timestamp": "datetime", "java.time.LocalDate": "date",
    "java.time.LocalDateTime": "datetime",
    "Integer": "int", "java.lang.Integer": "int", "int": "int",
    "Long": "bigint", "java.lang.Long": "bigint", "long": "bigint",
    "BigDecimal": "decimal", "java.math.BigDecimal": "decimal",
    "Double": "double", "java.lang.Double": "double",
    "Float": "float", "java.lang.Float": "float",
    "Boolean": "tinyint", "java.lang.Boolean": "tinyint", "boolean": "tinyint",
}

def snake(name):
    s = re.sub(r'(?<!^)(?=[A-Z])', '_', name).lower()
    return s

def rel_pkg(path):
    return path.split("/modules/", 1)[-1]  # e.g. "ssp/biz/entity/X.java"

def is_business(path):
    return rel_pkg(path).split("/")[0] in ("its", "ssp", "srm", "frc")

def domain_of(path):
    parts = rel_pkg(path).split("/")
    dom = parts[0] if parts else "other"
    sub = parts[1] if len(parts) > 1 and parts[1] in ("biz", "mst", "bi") else "other"
    return f"{dom}/{sub}"

FIELD_RE = re.compile(r'^\s*private\s+([\w.]+)\s+([A-Za-z_]\w*)\s*;')
TABLE_RE = re.compile(r'@TableName\(\s*"([^"]+)"')
APIMODEL_RE = re.compile(r'@ApiModelProperty\(value\s*=\s*"([^"]*)"')
EXCEL_RE = re.compile(r'@Excel\(name\s*=\s*"([^"]*)"')
DICTTBL_RE = re.compile(r'dictTable\s*=\s*"([^"]+)"')
DICTCODE_RE = re.compile(r'dicCode\s*=\s*"([^"]+)"')
COMMENT_RE = re.compile(r'/\*\*\s*(.*?)\s*\*/')

tables = {}   # name -> dict(domain, comment, cols=[(col,type,pk,note)], refs=[(col,tbl,code)])
order = []
cls2tbl = {}  # java class name -> physical table name（含同表多投影 + 繼承用）

files = [f for f in glob.glob(os.path.join(ROOT, "**", "entity", "*.java"), recursive=True)
         if is_business(f)]

for fp in files:
    src = open(fp, encoding="utf-8", errors="replace").read()
    m = TABLE_RE.search(src)
    if not m:
        continue
    tname = m.group(1)
    # class-level description
    cls_desc = ""
    cm = re.search(r'@Description:\s*(.+)', src)
    if cm:
        cls_desc = t2t(cm.group(1).strip())
    cls_m = re.search(r'public\s+class\s+(\w+)', src)
    cls_name = cls_m.group(1) if cls_m else os.path.basename(fp)[:-5]
    ext_m = re.search(r'\bclass\s+\w+\s+extends\s+(\w+)', src)
    parent_cls = ext_m.group(1) if ext_m else None
    cls2tbl[cls_name] = tname  # 每個 class 都登記（同表多投影 / 繼承解析用）
    cols, refs = [], []
    buf = []  # 累積 field 之前的註解/標註行
    for line in src.splitlines():
        fm = FIELD_RE.match(line)
        if not fm:
            buf.append(line)
            continue
        jtype, fname = fm.group(1), fm.group(2)
        btext = "\n".join(buf)
        if "static" in line or fname == "serialVersionUID":
            buf = []; continue
        if re.search(r'exist\s*=\s*false', btext):  # @TableField(exist=false) 非欄位
            buf = []; continue
        col = snake(fname)
        dtype = TYPE_MAP.get(jtype, "varchar")
        is_pk = ("@TableId" in btext) or (col == "id")
        # 描述
        note = ""
        am = APIMODEL_RE.search(btext)
        if am: note = am.group(1)
        if not note:
            cmt = COMMENT_RE.search(btext)
            if cmt: note = cmt.group(1)
        if not note:
            ex = EXCEL_RE.search(btext)
            if ex: note = ex.group(1)
        cols.append((col, dtype, is_pk, t2t(note)))
        # @Dict 關聯
        dt = DICTTBL_RE.search(btext)
        if dt:
            dc = DICTCODE_RE.search(btext)
            code = dc.group(1) if dc else "id"
            refs.append((col, dt.group(1), code))
        buf = []
    if tname in tables:
        # 同一物理表有多個 entity 投影（如 its_biz_job_report = Report/Confirm/Settle）→ 欄位取聯集。
        tgt = tables[tname]
        have = {c[0] for c in tgt["cols"]}
        tgt["cols"] += [c for c in cols if c[0] not in have]
        tgt["refs"] += refs
        if not tgt.get("parent_cls") and parent_cls:
            tgt["parent_cls"] = parent_cls
    else:
        tables[tname] = dict(domain=domain_of(fp), comment=cls_desc, cols=cols, refs=refs,
                             cls=cls_name, parent_cls=parent_cls)
        order.append(tname)

# 解析實體繼承（如 ItsBizJobReportPast extends ItsBizJobReport）：子表繼承父表欄位 + 關聯。
# 用全域 class→table 映射（含同表多投影），避免被 dedup 漏掉父類別。
for t, info in tables.items():
    pc = info.get("parent_cls")
    if pc and pc in cls2tbl and cls2tbl[pc] != t:
        pinfo = tables.get(cls2tbl[pc])
        if pinfo:
            have = {c[0] for c in info["cols"]}
            info["cols"] = [c for c in pinfo["cols"] if c[0] not in have] + info["cols"]
            info["refs"] = pinfo["refs"] + info["refs"]

# ---- emit DBML ----
out = []
# group by domain
by_dom = {}
for t in order:
    by_dom.setdefault(tables[t]["domain"], []).append(t)

DOMAIN_TITLE = {
    "its/biz":"ITS 業務（工單/維修/維保/專案）","its/mst":"ITS 主檔","its/bi":"ITS 分析/報表(多為視圖)",
    "ssp/biz":"SSP 門市作業","ssp/mst":"SSP 主檔","ssp/bi":"SSP 分析",
    "srm/biz":"SRM 供應鏈","srm/mst":"SRM 主檔","frc/biz":"FRC 設施合約","frc/other":"FRC",
}

all_refs = []
for dom in ["its/biz","its/mst","its/bi","ssp/biz","ssp/mst","ssp/bi","srm/biz","srm/mst","frc/biz","frc/other","other"]:
    if dom not in by_dom: continue
    out.append(f"// ===== {dom}  {DOMAIN_TITLE.get(dom,'')} =====")
    for t in by_dom[dom]:
        info = tables[t]
        is_view = t.endswith("_view") or t.endswith("_v") or t.endswith("_summary_v")
        hdr = f"Table {t} {{"
        out.append(hdr)
        seen_cols = set()
        for (col, dtype, pk, note) in info["cols"]:
            if col in seen_cols:  # 同表重複欄位（罕見）→ 去重，避免 DBML 解析失敗
                continue
            seen_cols.add(col)
            attrs = []
            if pk: attrs.append("pk")
            noteclean = re.sub(r"[\[\]'\r\n]", "", note).replace('"', "") if note else ""
            if noteclean: attrs.append(f"note: '{noteclean}'")
            astr = f" [{', '.join(attrs)}]" if attrs else ""
            out.append(f"  {col} {dtype}{astr}")
        tnote = info["comment"] + (" (VIEW)" if is_view else "")
        out.append(f"  Note: '{tnote}'")
        out.append("}")
        for (col, rtbl, rcode) in info["refs"]:
            all_refs.append((t, col, rtbl, snake(rcode)))
    out.append("")

# 為「被參照但未掃描到」的外部/字典/視圖表產生 stub，讓所有 Ref 都能解析（DBML 需兩端皆定義）。
defined = set(tables.keys())
ext_cols = {}  # rtbl -> set(rcode)
for (t, col, rtbl, rcode) in all_refs:
    if rtbl not in defined:
        ext_cols.setdefault(rtbl, set()).add(snake(rcode))
if ext_cols:
    out.append("// ===== external / 字典 / 視圖（被 @Dict 參照，未納入本次業務實體掃描；以 stub 表示）=====")
    for rtbl in sorted(ext_cols):
        out.append(f"Table {rtbl} {{")
        for i, c in enumerate(sorted(ext_cols[rtbl])):
            out.append(f"  {c} varchar{' [pk]' if i == 0 else ''}")
        kind = "VIEW" if rtbl.endswith(("_view", "_v")) else "framework/dict"
        out.append(f"  Note: '外部參照表（{kind}）：sys_*/字典/視圖或其他模組主檔'")
        out.append("}")
    out.append("")

out.append("// ===== Relationships (from @Dict dictTable; many-to-one) =====")
emitted = set()
for (t, col, rtbl, rcode) in all_refs:
    rcode = snake(rcode)
    key = (t, col, rtbl, rcode)
    if key in emitted: continue
    emitted.add(key)
    out.append(f"Ref: {t}.{col} > {rtbl}.{rcode}")

dbml = "\n".join(out)
open("/tmp/its_schema.dbml","w",encoding="utf-8").write(dbml)

# stats
ntab = len(tables)
ncol = sum(len(v["cols"]) for v in tables.values())
nref = len(emitted)
print(f"tables={ntab} columns={ncol} refs={nref} lines={len(out)}")
print("by domain:", {d: len(v) for d,v in sorted(by_dom.items())})
print("--- sample (its_mst_ware_house) ---")
for line in dbml.splitlines():
    if line.startswith("Table its_mst_ware_house") :
        idx = dbml.splitlines().index(line)
        print("\n".join(dbml.splitlines()[idx:idx+20])); break
