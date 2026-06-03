# .docker/postgres/Dockerfile — 自訂 PostgreSQL 18 primary image
#
# 把 replication 初始化腳本烤進 image（而非 bind mount），確保 entrypoint 能可靠地以
# 可執行檔方式跑它（bind mount 在 Docker Desktop 下 exec 權限不穩定）。
# build context = .docker/（見 docker-compose.dev.yml 的 postgres-primary.build）。
FROM postgres:18-alpine
COPY initdb/primary/00-replication.sh /docker-entrypoint-initdb.d/00-replication.sh
RUN chmod 0755 /docker-entrypoint-initdb.d/00-replication.sh
