#!/bin/sh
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

# Build do advpp-dbapi-bridge (ponte AdvPP <-> dbapi.so/dbapi.dll Aquele-Que-Não-Deve-Ser-Nomeado).
# Uso: ./build.sh [saida]   (default: ./advpp-dbapi-bridge)
#      CXX=x86_64-w64-mingw32-g++-posix ./build.sh out.exe   (Windows)
set -eu
DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
OUT=${1:-$DIR/advpp-dbapi-bridge}
CXX=${CXX:-g++}
case "$($CXX -dumpmachine)" in
  *mingw*) LIBS="-static -lws2_32 -ldbghelp" ;;  # .exe sem DLL de runtime
  *)       LIBS="-ldl -lpthread" ;;
esac
$CXX -O2 -Wall -Wextra -o "$OUT" "$DIR/bridge.cpp" $LIBS
echo "build ok: $OUT"
