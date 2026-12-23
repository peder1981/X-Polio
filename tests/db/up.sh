#!/bin/bash
# Sobe os 4 bancos reais de teste do X-Polio (Postgres, SQL Server, Oracle, MySQL)
# em containers xp-pg, xp-mssql, xp-ora e xp-mysql, com senhas geradas na hora.
# Não mexe em nenhum outro container. As variáveis ADVPP_TEST_* vão para o
# arquivo $XP_DB_ENV (modo 0600; padrão tests/db/.env.local, ignorado pelo git)
# e nunca são impressas. Uso:  tests/db/up.sh && . tests/db/.env.local && tests/db/run.sh
set -eu
cd "$(dirname "$0")"
ENVF=${XP_DB_ENV:-$PWD/.env.local}
PG_PORT=${XP_PG_PORT:-15432}; MSSQL_PORT=${XP_MSSQL_PORT:-11433}
ORA_PORT=${XP_ORA_PORT:-11521}; MYSQL_PORT=${XP_MYSQL_PORT:-13306}
for n in xp-pg xp-mssql xp-ora xp-mysql; do
  if docker ps -a --format '{{.Names}}' | grep -qx "$n"; then echo "$n já existe: rode down.sh antes" >&2; exit 1; fi
done
umask 077
# senha forte e só alfanumérica (evita escapes em URL/shell); 'Xp' + dígitos satisfaz a política do SQL Server
gen() { echo "Xp$(head -c 24 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 18)9a"; }
PG=$(gen); MS=$(gen); OR=$(gen); MY=$(gen)
cat > "$ENVF" <<ENV
export ADVPP_TEST_PG_HOST=127.0.0.1 ADVPP_TEST_PG_PORT=$PG_PORT ADVPP_TEST_PG_DB=postgres ADVPP_TEST_PG_USER=postgres ADVPP_TEST_PG_PASSWORD=$PG
export ADVPP_TEST_MSSQL_HOST=127.0.0.1 ADVPP_TEST_MSSQL_PORT=$MSSQL_PORT ADVPP_TEST_MSSQL_DB=master ADVPP_TEST_MSSQL_USER=sa ADVPP_TEST_MSSQL_PASSWORD=$MS
export ADVPP_TEST_ORA_HOST=127.0.0.1 ADVPP_TEST_ORA_PORT=$ORA_PORT ADVPP_TEST_ORA_SERVICE=FREEPDB1 ADVPP_TEST_ORA_USER=system ADVPP_TEST_ORA_PASSWORD=$OR
export ADVPP_TEST_MYSQL_HOST=127.0.0.1 ADVPP_TEST_MYSQL_PORT=$MYSQL_PORT ADVPP_TEST_MYSQL_DB=xptest ADVPP_TEST_MYSQL_USER=root ADVPP_TEST_MYSQL_PASSWORD=$MY
export ADVPP_TEST_MVC=1
ENV
chmod 600 "$ENVF"
LBL="--label xpolio.testdb=1"
docker run -d --name xp-pg $LBL -p 127.0.0.1:$PG_PORT:5432 -e POSTGRES_PASSWORD="$PG" postgres:16 >/dev/null
docker run -d --name xp-mssql $LBL -p 127.0.0.1:$MSSQL_PORT:1433 -e ACCEPT_EULA=Y -e MSSQL_SA_PASSWORD="$MS" mcr.microsoft.com/mssql/server:2022-latest >/dev/null
docker run -d --name xp-ora $LBL -p 127.0.0.1:$ORA_PORT:1521 -e ORACLE_PASSWORD="$OR" gvenzl/oracle-free:slim >/dev/null
docker run -d --name xp-mysql $LBL -p 127.0.0.1:$MYSQL_PORT:3306 -e MYSQL_ROOT_PASSWORD="$MY" -e MYSQL_DATABASE=xptest mysql:8.4 >/dev/null
echo "containers criados; aguardando ficarem prontos (Oracle leva ~1-2 min)..."
wait_for() { # nome, comando de prontidão
  local n=$1; shift
  for i in $(seq 1 120); do
    if docker exec "$n" "$@" >/dev/null 2>&1; then echo "$n pronto"; return 0; fi
    sleep 3
  done
  echo "$n NÃO ficou pronto" >&2; return 1
}
wait_for xp-pg pg_isready -U postgres
wait_for xp-mysql sh -c "MYSQL_PWD=\"\$MYSQL_ROOT_PASSWORD\" mysql -uroot -h127.0.0.1 -e 'select 1'"
wait_for xp-mssql sh -c "/opt/mssql-tools18/bin/sqlcmd -C -S localhost -U sa -P \"\$MSSQL_SA_PASSWORD\" -Q 'select 1' || /opt/mssql-tools/bin/sqlcmd -S localhost -U sa -P \"\$MSSQL_SA_PASSWORD\" -Q 'select 1'"
wait_for xp-ora sh -c "echo 'select 1 from dual;' | sqlplus -s system/\"\$ORACLE_PASSWORD\"@//localhost/FREEPDB1 | grep -q 1"
echo "ambiente pronto. Carregue as variáveis com: . $ENVF"
