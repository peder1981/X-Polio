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

# Gera o .vsix da extensão AdvPL/TLPP com o compilador embutido pras 4
# plataformas suportadas (linux-x64, linux-arm64, win32-x64, darwin-arm64).
#
# Uso: tools/vscode-advpl/build-vsix.sh [VERSION]
# Sem VERSION, usa a versão do package.json. O advplc é compilado AQUI, do
# fonte atual, com as mesmas opções do workflow de release — antes o script
# copiava de dist/, que o alvo "make cross" deixou de atualizar, e o .vsix
# saía com um compilador antigo dentro.
set -e

cd "$(dirname "$0")"
ROOT="$(cd ../.. && pwd)"
PKGVER="$(sed -n 's/^[[:space:]]*"version": "\([^"]*\)".*/\1/p' package.json | head -1)"
VERSION="${1:-$PKGVER}"
VERSION="${VERSION#v}"
if [ "$VERSION" != "$PKGVER" ]; then
    echo "ERRO: versão pedida ($VERSION) difere do package.json ($PKGVER). Ajuste o package.json primeiro." >&2
    exit 1
fi

LDFLAGS="-s -w -X main.version=v$VERSION"
build() { # build GOOS GOARCH destino
    echo "  advplc $1/$2 -> $3"
    (cd "$ROOT" && CGO_ENABLED=0 GOOS="$1" GOARCH="$2" go build -trimpath -ldflags "$LDFLAGS" \
        -o "$ROOT/tools/vscode-advpl/$3" ./cmd/advplc)
}

echo "Compilando advplc v$VERSION para as 4 plataformas..."
mkdir -p bin/linux-x64 bin/linux-arm64 bin/win32-x64 bin/darwin-arm64
build linux amd64 bin/linux-x64/advplc
build linux arm64 bin/linux-arm64/advplc
build windows amd64 bin/win32-x64/advplc.exe
build darwin arm64 bin/darwin-arm64/advplc
chmod +x bin/linux-x64/advplc bin/linux-arm64/advplc bin/darwin-arm64/advplc

# Cada binário tem de carregar a versão certa (vale para os 4, inclusive os
# que não rodam nesta máquina).
for f in bin/linux-x64/advplc bin/linux-arm64/advplc bin/win32-x64/advplc.exe bin/darwin-arm64/advplc; do
    if ! grep -aq "v$VERSION" "$f"; then
        echo "ERRO: $f não contém a versão v$VERSION" >&2
        exit 1
    fi
done

echo "Empacotando .vsix..."
if command -v vsce >/dev/null 2>&1; then
    vsce package
else
    npx --yes @vscode/vsce package
fi

VSIX="advpl-tlpp-advpp-$VERSION.vsix"
[ -f "$VSIX" ] || { echo "ERRO: $VSIX não foi gerado" >&2; exit 1; }
echo "Pronto: $VSIX (advplc v$VERSION nas 4 plataformas)"
