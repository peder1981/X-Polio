#!/bin/bash
# Roda a integração com bancos reais (usa as variáveis ADVPP_TEST_* já no
# ambiente: carregue o arquivo gerado por up.sh ou deixe o CI defini-las).
# Sai com falha se algum teste falhar OU for pulado por falta de banco.
set -u
cd "$(dirname "$0")/../.."
: "${ADVPP_TEST_PG_PASSWORD:?defina ADVPP_TEST_PG_PASSWORD (ver tests/db/up.sh)}"
: "${ADVPP_TEST_MSSQL_PASSWORD:?}" "${ADVPP_TEST_ORA_PASSWORD:?}" "${ADVPP_TEST_MYSQL_PASSWORD:?}"
export ADVPP_TEST_MVC=1
OUT=$(mktemp)
go test -tags=integration -count=1 -v -timeout 20m ./pkg/db ./pkg/vm \
  -run 'Integration|Integracao|^TestRemote|TestDadosBateria|TestMySQL' 2>&1 | tee "$OUT"
rc=${PIPESTATUS[0]}
for b in postgres mssql oracle mysql; do
  p=$(grep -cE -- "--- PASS: .*/$b( |$)" "$OUT"); s=$(grep -cE -- "--- SKIP: .*/$b( |$)" "$OUT"); f=$(grep -cE -- "--- FAIL: .*/$b( |$)" "$OUT")
  echo "banco $b: $p passaram, $f falharam, $s pulados"
  [ "$s" -eq 0 ] || rc=1
done
rm -f "$OUT"
exit $rc
