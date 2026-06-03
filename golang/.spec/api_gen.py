#!/usr/bin/env python3
# 由 JeecgBoot 實體產生 ITS Go 後端「全表 RESTful API」三件套：
#   1) migrations/000006_legacy_schema.{up,down}.sql   PG DDL（176 表，1:1 舊欄名）
#   2) internal/model/legacy_*.go                       GORM models（欄位 1:1 舊欄名）
#   3) internal/routes/legacy_entities.go               genericEntities 全量註冊
# 決策：欄位 1:1 沿用舊欄名；唯讀 = view/_his/_past/log_*/ftp_*；其餘可寫。
import os, re, glob

ROOT = "/Users/justin/Desktop/anti_projects/its/NECSL-ITS/its_next_backend/jeecg-boot-module-system/src/main/java/org/jeecg/modules"
OUT  = "/Users/justin/Desktop/anti_projects/its/golang"
SKIP_TABLES = {"its_mst_ware_house"}  # 已於 PoC 手工建模 / 路由，避免重複宣告

TYPE_MAP = {
    "String":"varchar","java.lang.String":"varchar","Date":"datetime","java.util.Date":"datetime",
    "java.sql.Date":"date","java.sql.Timestamp":"datetime","java.time.LocalDate":"date","java.time.LocalDateTime":"datetime",
    "Integer":"int","java.lang.Integer":"int","int":"int","Long":"bigint","java.lang.Long":"bigint","long":"bigint",
    "BigDecimal":"decimal","java.math.BigDecimal":"decimal","Double":"double","java.lang.Double":"double",
    "Float":"float","java.lang.Float":"float","Boolean":"tinyint","java.lang.Boolean":"tinyint","boolean":"tinyint",
}
GO_TYPE = {"varchar":"string","datetime":"time.Time","date":"time.Time","int":"int","bigint":"int64",
           "decimal":"float64","double":"float64","float":"float64","tinyint":"int"}
PG_TYPE = {"varchar":"varchar","datetime":"timestamptz","date":"date","int":"integer","bigint":"bigint",
           "decimal":"numeric","double":"double precision","float":"real","tinyint":"smallint"}

def snake(name): return re.sub(r'(?<!^)(?=[A-Z])', '_', name).lower()
def pascal(s): return "".join(p[:1].upper()+p[1:] for p in s.split("_") if p)
def rel_pkg(p): return p.split("/modules/",1)[-1]
def is_business(p): return rel_pkg(p).split("/")[0] in ("its","ssp","srm","frc")
def domain_of(p):
    parts=rel_pkg(p).split("/"); dom=parts[0]
    sub=parts[1] if len(parts)>1 and parts[1] in ("biz","mst","bi") else "other"
    return dom, sub

FIELD_RE=re.compile(r'^\s*private\s+([\w.]+)\s+([A-Za-z_]\w*)\s*;')
TABLE_RE=re.compile(r'@TableName\(\s*"([^"]+)"')
DICTTBL_RE=re.compile(r'dictTable\s*=\s*"([^"]+)"')
DICTCODE_RE=re.compile(r'dicCode\s*=\s*"([^"]+)"')

tables={}; order=[]; cls2tbl={}
for fp in glob.glob(os.path.join(ROOT,"**","entity","*.java"),recursive=True):
    if not is_business(fp): continue
    src=open(fp,encoding="utf-8",errors="replace").read()
    m=TABLE_RE.search(src)
    if not m: continue
    tname=m.group(1)
    cls_m=re.search(r'public\s+class\s+(\w+)',src)
    cls_name=cls_m.group(1) if cls_m else os.path.basename(fp)[:-5]
    ext_m=re.search(r'\bclass\s+\w+\s+extends\s+(\w+)',src)
    parent_cls=ext_m.group(1) if ext_m else None
    cls2tbl[cls_name]=tname
    dom,sub=domain_of(fp)
    cols=[]; refs=[]; buf=[]
    for line in src.splitlines():
        fm=FIELD_RE.match(line)
        if not fm:
            buf.append(line); continue
        jtype,fname=fm.group(1),fm.group(2); btext="\n".join(buf)
        if "static" in line or fname=="serialVersionUID": buf=[]; continue
        if re.search(r'exist\s*=\s*false',btext): buf=[]; continue
        col=snake(fname); dtype=TYPE_MAP.get(jtype,"varchar")
        is_pk=("@TableId" in btext) or (col=="id")
        cols.append((col,dtype,is_pk))
        dt=DICTTBL_RE.search(btext)
        if dt:
            dc=DICTCODE_RE.search(btext); refs.append(col)
        buf=[]
    if tname in tables:
        tgt=tables[tname]; have={c[0] for c in tgt["cols"]}
        tgt["cols"]+=[c for c in cols if c[0] not in have]; tgt["refs"]+=refs
        if not tgt["parent_cls"] and parent_cls: tgt["parent_cls"]=parent_cls
    else:
        tables[tname]=dict(dom=dom,sub=sub,cols=cols,refs=refs,parent_cls=parent_cls); order.append(tname)

# 繼承：子表補上父表欄位
for t,info in tables.items():
    pc=info["parent_cls"]
    if pc and pc in cls2tbl and cls2tbl[pc]!=t:
        p=tables.get(cls2tbl[pc])
        if p:
            have={c[0] for c in info["cols"]}
            info["cols"]=[c for c in p["cols"] if c[0] not in have]+info["cols"]
            info["refs"]=p["refs"]+info["refs"]

def is_readonly(t):
    return (t.endswith(("_view","_v","_summary_v")) or "_his" in t or "_past" in t
            or t.startswith(("log_","ftp_")) or "_log" in t)

EXACT_CANDIDATES=["business_no","store_code","sys_org_code","state","status","jobtype","jobcode","qc_no","class_code","maker_code"]
SEARCH_RE=re.compile(r'(name|code|no|title|subject|jobcode|^id$)')

models={}  # (dom,sub)->[struct text]; group files
mig_up=[]; mig_down=[]; entities=[]
gen=skipped=0
for t in order:
    if t in SKIP_TABLES: skipped+=1; continue
    info=tables[t]
    # dedup cols by name; dedup go field by pascal
    seen=set(); cols=[]
    for (c,dt,pk) in info["cols"]:
        if c in seen: continue
        seen.add(c); cols.append((c,dt,pk))
    if not cols: continue
    gen+=1
    pk_cols=[c for c in cols if c[2]]
    pk = pk_cols[0] if pk_cols else cols[0]
    pkcol, pkdt = pk[0], pk[1]
    pktype = {"int":"int","bigint":"int64"}.get(pkdt,"string")
    ro = is_readonly(t) or (not pk_cols)
    struct=pascal(t)

    # ---- GORM model ----
    lines=[f"// {struct} 對應舊表 {t}（1:1 舊欄名）。", f"type {struct} struct {{"]
    used_time=False; seen_f=set()
    for (c,dt,pk) in cols:
        fld=pascal(c)
        if fld in seen_f:  # 欄位 Go 名衝突 → 加尾碼
            fld=fld+"_"+str(len(seen_f))
        seen_f.add(fld)
        gt=GO_TYPE.get(dt,"string")
        if gt=="time.Time": used_time=True
        tag=f"column:{c}"
        is_this_pk = (c==pkcol)
        if is_this_pk:
            gotype=gt
            if dt=="varchar" and c=="id":
                tag+=";primaryKey;default:gen_random_uuid()"
            else:
                tag+=";primaryKey"
        else:
            gotype="*"+gt
        lines.append(f'\t{fld} {gotype} `gorm:"{tag}" json:"{c}"`')
    lines.append("}")
    lines.append(f'func ({struct}) TableName() string {{ return "{t}" }}')
    models.setdefault((info["dom"],info["sub"]),{"structs":[],"time":False})
    models[(info["dom"],info["sub"])]["structs"].append("\n".join(lines))
    if used_time: models[(info["dom"],info["sub"])]["time"]=True

    # ---- migration DDL ----
    ddl=[f'CREATE TABLE IF NOT EXISTS "{t}" (']
    coldefs=[]
    for (c,dt,pk) in cols:
        pgt=PG_TYPE.get(dt,"varchar")
        if c==pkcol:
            if dt=="varchar" and c=="id":
                coldefs.append(f'  "{c}" {pgt} PRIMARY KEY DEFAULT (gen_random_uuid())::text')
            else:
                coldefs.append(f'  "{c}" {pgt} PRIMARY KEY')
        else:
            coldefs.append(f'  "{c}" {pgt}')
    ddl.append(",\n".join(coldefs)); ddl.append(");")
    mig_up.append("\n".join(ddl))
    mig_down.append(f'DROP TABLE IF EXISTS "{t}";')

    # ---- EntityConfig ----
    searchf=[c for (c,dt,pk) in cols if dt=="varchar" and SEARCH_RE.search(c) and c!=pkcol][:4]
    exact=[c for c in EXACT_CANDIDATES if c in seen]
    for r in info["refs"]:
        if r in seen and r not in exact and r!=pkcol: exact.append(r)
    exact=exact[:8]
    default_order = "create_time.desc" if "create_time" in seen else (f"{pkcol}.desc")
    e=(f'\t"/{t.replace("_","-")}": {{NewModel: func() any {{ return &model.{struct}{{}} }}, '
       f'NewSlice: func() any {{ return &[]model.{struct}{{}} }}, PKColumn: "{pkcol}", PKType: "{pktype}", '
       f'SearchFields: []string{{{", ".join(chr(34)+s+chr(34) for s in searchf)}}}, '
       f'ExactFilters: []string{{{", ".join(chr(34)+s+chr(34) for s in exact)}}}, '
       f'DefaultOrder: "{default_order}", ReadOnly: {"true" if ro else "false"}}},')
    entities.append(e)

# ---- write model files ----
DOMSUB_FILE={("its","biz"):"legacy_its_biz",("its","mst"):"legacy_its_mst",
             ("ssp","biz"):"legacy_ssp_biz",("ssp","mst"):"legacy_ssp_mst",
             ("srm","biz"):"legacy_srm",("srm","mst"):"legacy_srm",("frc","biz"):"legacy_frc"}
filebuf={}
for (dom,sub),data in models.items():
    fn=DOMSUB_FILE.get((dom,sub),f"legacy_{dom}_{sub}")
    filebuf.setdefault(fn,{"structs":[],"time":False})
    filebuf[fn]["structs"]+=data["structs"]; filebuf[fn]["time"]=filebuf[fn]["time"] or data["time"]
for fn,data in filebuf.items():
    hdr="package model\n\n"
    if data["time"]: hdr+='import "time"\n\n'
    hdr+="// Code generated by .spec/api_gen.py (legacy 1:1). DO NOT EDIT by hand.\n\n"
    open(f"{OUT}/internal/model/{fn}.go","w",encoding="utf-8").write(hdr+"\n\n".join(data["structs"])+"\n")

# ---- write migration ----
up="-- 000006_legacy_schema.up.sql — 舊系統 176 業務表（1:1 舊欄名；自動生成）\n\n"+"\n\n".join(mig_up)+"\n"
open(f"{OUT}/migrations/000006_legacy_schema.up.sql","w",encoding="utf-8").write(up)
down="-- 000006_legacy_schema.down.sql\n"+"\n".join(reversed(mig_down))+"\n"
open(f"{OUT}/migrations/000006_legacy_schema.down.sql","w",encoding="utf-8").write(down)

# ---- write routes/legacy_entities.go ----
r=("package routes\n\n"
   "import (\n\t\"github.com/anti-projects/its-backend/internal/handler\"\n"
   "\t\"github.com/anti-projects/its-backend/internal/model\"\n)\n\n"
   "// Code generated by .spec/api_gen.py. DO NOT EDIT by hand.\n"
   "// legacyEntities 回傳全部舊系統業務表的 Generic CRUD 設定（1:1 舊欄名）。\n"
   "func legacyEntities() map[string]handler.EntityConfig {\n"
   "\treturn map[string]handler.EntityConfig{\n"
   +"\n".join(entities)+
   "\n\t}\n}\n")
open(f"{OUT}/internal/routes/legacy_entities.go","w",encoding="utf-8").write(r)

print(f"generated tables={gen} skipped={skipped}")
print("model files:", sorted(set(filebuf)))
print("migration tables:", len(mig_up), "| entities:", len(entities))
