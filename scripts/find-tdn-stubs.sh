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

# scripts/find-tdn-stubs.sh
# Varre ~/tdn-advpl-mirror/ e lista toda página que os crawlers marcaram
# como stub genuíno do TDN (sem Sintaxe/Parâmetros/Retorno reais).
set -euo pipefail
MIRROR="$HOME/tdn-advpl-mirror"
OUT="docs/_archive/tdn-gap-stubs.md"

echo "# TDN — Gaps sem especificação real" > "$OUT"
echo "" >> "$OUT"
echo "Gerado por \`scripts/find-tdn-stubs.sh\` a partir de \`~/tdn-advpl-mirror/\`." >> "$OUT"
echo "Páginas do TDN sem corpo real (stub) — não implementar sem spec." >> "$OUT"
echo "" >> "$OUT"

find "$MIRROR" -name "*.md" | while read -r f; do
  rel="${f#"$MIRROR"/}"
  if grep -qi "stub\|página vazia\|sem conteúdo\|genuine.*empty\|nota:.*vazi" "$f" 2>/dev/null; then
    lines=$(wc -l < "$f")
    if [ "$lines" -lt 20 ]; then
      name=$(basename "$f" .md)
      cat_path=$(dirname "$rel")
      url=$(grep -m1 '^https://tdn.totvs.com' "$f" || echo "?")
      echo "- $name ($cat_path) — $url" >> "$OUT"
    fi
  fi
done
