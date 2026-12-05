#!/usr/bin/env bash
# X-Polio — compilador AdvPL/TLPP e toolchain
# Copyright (C) 2026 Peder Munksgaard
#
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU Affero General Public License as published
# by the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# This program is distributed in the hope that it will be useful,
# but WITHOUT ANY WARRANTY; without even the implied warranty of
# MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
# GNU Affero General Public License for more details.
#
# You should have received a copy of the GNU Affero General Public License
# along with this program.  If not, see <https://www.gnu.org/licenses/>.

# Monta o corpus de codigo para o dev_nn: concatena todos os fontes AdvPL/TLPP do
# repo (exceto binarios) em tests/llm/code_corpus.txt. Rode da raiz do projeto.
set -euo pipefail
cd "$(dirname "$0")/../.."   # raiz do projeto
OUT="tests/llm/code_corpus.txt"
: > "$OUT"
find . -type f \( -name '*.prw' -o -name '*.tlpp' -o -name '*.prg' -o -name '*.ch' \) \
    | grep -v '/bin/' \
    | sort \
    | while read -r f; do
        cat "$f" >> "$OUT"
        printf '\n\n' >> "$OUT"
    done
echo "code_corpus.txt: $(wc -c < "$OUT") bytes, $(find . -type f \( -name '*.prw' -o -name '*.tlpp' -o -name '*.prg' -o -name '*.ch' \) | grep -vc '/bin/') fontes"
