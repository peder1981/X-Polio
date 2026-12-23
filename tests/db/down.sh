#!/bin/bash
# Para e remove só os containers de teste do X-Polio (xp-pg, xp-mssql, xp-ora, xp-mysql)
# e apaga o arquivo de variáveis. As imagens ficam.
cd "$(dirname "$0")"
docker rm -f -v xp-pg xp-mssql xp-ora xp-mysql 2>/dev/null
rm -f "${XP_DB_ENV:-$PWD/.env.local}"
