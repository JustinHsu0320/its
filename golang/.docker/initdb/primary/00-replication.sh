#!/bin/sh
# 00-replication.sh — primary 初始化：建立 streaming replication 角色 + 開放 replication 連線。
#
# 由官方 postgres image 的 docker-entrypoint-initdb.d 機制執行一次。
# 本檔被 COPY 進自訂 primary image（.docker/postgres/Dockerfile）並設為可執行，
# 避免 bind-mount 下 exec 權限不穩定造成 "bad interpreter / Permission denied"。
#
# 僅供 DEV：replication 連線採 trust（容器內網段）；正式環境請改 scram + 限制來源網段 + secret。
set -e

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<EOSQL
DO \$do\$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'replicator') THEN
    CREATE ROLE replicator WITH REPLICATION LOGIN PASSWORD 'replpassword';
  END IF;
END
\$do\$;
EOSQL

# 開放 replica 以 replicator 身分建立 replication 連線（dev：trust，免密碼）。
echo "host replication replicator all trust" >> "$PGDATA/pg_hba.conf"
echo "[initdb] replication role + pg_hba entry ready"
