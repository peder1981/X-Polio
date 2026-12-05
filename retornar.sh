#!/bin/bash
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

# Script para retornar ao contexto unstable
set -e

echo "═══════════════════════════════════════════════════════════════"
echo "  RETORNANDO AO CONTEXTO UNSTABLE"
echo "═══════════════════════════════════════════════════════════════"
echo ""

cd /home/peder/Projetos/AdvPP-unstable
git checkout unstable 2>/dev/null || true

echo "📍 Diretório: $(pwd)"
echo "📍 Branch: $(git branch --show-current)"
echo "📍 Commit: $(git rev-parse --short HEAD)"
echo ""
echo "📄 Contexto:"
head -40 CONTEXT.md
echo ""
echo "═══════════════════════════════════════════════════════════════"
echo "  Para ver mais detalhes:"
echo "    cat CONTEXT.md"
echo "    cat git-status.txt"
echo "═══════════════════════════════════════════════════════════════"
