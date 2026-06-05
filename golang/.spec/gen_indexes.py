#!/usr/bin/env python3
# 產生 migrations/000007_legacy_indexes.{up,down}.sql：
#   針對 legacy_entities.go 每張表的 ExactFilters（等值過濾欄）+ DefaultOrder 排序欄 建 btree index，
#   解決 list/filter 的 seq-scan。欄位存在性以 model/*.go 的 json tag 把關。
# 全繁體中文（見 CLAUDE.md）。需求對齊：?col=（等值）走 btree；?q=（ILIKE）需 trigram，不在此處理。
import re, glob, os, hashlib

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))  # its/golang
SKIP = {"its_mst_ware_house"}  # 已於 000005 建好索引（business_no / deleted_at / unique code）

# 1) model 欄位（table -> set(cols)）
table_cols = {}
for f in glob.glob(f"{ROOT}/internal/model/*.go"):
    src = open(f, encoding="utf-8").read()
    for sm in re.finditer(r'type (\w+) struct \{(.*?)\n\}', src, re.S):
        name, body = sm.group(1), sm.group(2)
        cols = {c for c in re.findall(r'json:"([^",]+)"', body) if c and c != "-"}
        tn = re.search(r'func \(' + name + r'\) TableName\(\) string \{ return "([^"]+)" \}', src)
        if tn:
            table_cols[tn.group(1)] = cols

# 2) legacy_entities.go：table -> {exact[], order_col, pk}
def parse_list(mm):
    return [x.strip().strip('"') for x in mm.group(1).split(",") if x.strip()] if mm else []

specs = []
for line in open(f"{ROOT}/internal/routes/legacy_entities.go", encoding="utf-8"):
    m = re.match(r'\s*"(/[a-z0-9-]+)":\s*\{', line)
    if not m:
        continue
    table = m.group(1)[1:].replace("-", "_")
    if table in SKIP:
        continue
    pk = (re.search(r'PKColumn:\s*"([^"]*)"', line) or None)
    pk = pk.group(1) if pk else "id"
    exact = parse_list(re.search(r'ExactFilters:\s*\[\]string\{([^}]*)\}', line))
    do = re.search(r'DefaultOrder:\s*"([^"]*)"', line)
    order_col = do.group(1).split(".")[0] if do else ""
    specs.append((table, pk, exact, order_col))

# 3) 生成索引清單
used_names = set()
def idx_name(table, col):
    base = f"idx_{table}_{col}"
    if len(base) <= 63:
        name = base
    else:
        h = hashlib.md5((table + "." + col).encode()).hexdigest()[:8]
        name = ("idx_" + f"{table}_{col}"[:49] + "_" + h)[:63]
    # 去重（極少數截斷碰撞）
    n, k = name, 1
    while n in used_names:
        n = (name[:60] + f"_{k}")[:63]; k += 1
    used_names.add(n)
    return n

ups, downs = [], []
n_idx = n_tbl = 0
for table, pk, exact, order_col in specs:
    cols = table_cols.get(table, set())
    # 索引欄 = ExactFilters ∪ {排序欄}，需存在於表、且非 PK（PK 已有 unique index）
    targets = []
    for c in exact + ([order_col] if order_col else []):
        if c and c in cols and c != pk and c not in targets:
            targets.append(c)
    if not targets:
        continue
    n_tbl += 1
    ups.append(f'-- {table}')
    for c in targets:
        name = idx_name(table, c)
        ups.append(f'CREATE INDEX IF NOT EXISTS {name} ON "{table}" ("{c}");')
        downs.append(f'DROP INDEX IF EXISTS {name};')
        n_idx += 1
    ups.append("")

header = (f"-- 000007_legacy_indexes.up.sql — 為 175 張舊表的 ExactFilters + 排序欄建 btree 索引\n"
          f"-- 由 .spec/gen_indexes.py 產生；共 {n_tbl} 張表 / {n_idx} 條索引。\n"
          f"-- 等值過濾（?col=value）與 ORDER BY 走 btree；模糊搜尋（?q= ILIKE）若要加速需另建 pg_trgm GIN。\n\n")
open(f"{ROOT}/migrations/000007_legacy_indexes.up.sql", "w", encoding="utf-8").write(header + "\n".join(ups) + "\n")
open(f"{ROOT}/migrations/000007_legacy_indexes.down.sql", "w", encoding="utf-8").write(
    "-- 000007_legacy_indexes.down.sql\n" + "\n".join(downs) + "\n")

print(f"tables_indexed={n_tbl}  indexes={n_idx}")
print(f"-> migrations/000007_legacy_indexes.up.sql / .down.sql")
