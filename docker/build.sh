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

# Script para construir imagem Docker do Protheus

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROTHEUS_SRC="/home/peder/Aquele-Que-Não-Deve-Ser-Nomeado Linha - Protheus"
IMAGE_NAME="protheus-compile-custom"
IMAGE_TAG="12.1.2510-custom"

echo "=== Build Imagem Protheus Custom ==="
echo "Fonte: $PROTHEUS_SRC"
echo "Imagem: ${IMAGE_NAME}:${IMAGE_TAG}"

# Verificar se fonte existe
if [ ! -d "$PROTHEUS_SRC" ]; then
    echo "Erro: Diretório fonte não encontrado: $PROTHEUS_SRC"
    exit 1
fi

# Criar contexto de build temporário
BUILD_CTX="/tmp/protheus-build-$$"
mkdir -p "$BUILD_CTX/docker/protheus"
mkdir -p "$BUILD_CTX/docker/dbaccess"

# Copiar arquivos
echo "Copiando arquivos..."
cp -r "$PROTHEUS_SRC/protheus" "$BUILD_CTX/docker/protheus/"
cp -r "$PROTHEUS_SRC/dbaccess" "$BUILD_CTX/docker/dbaccess/"
cp "$SCRIPT_DIR/protheus/Dockerfile" "$BUILD_CTX/docker/"

# Construir imagem
echo "Construindo imagem..."
cd "$BUILD_CTX"
docker build \
    --build-arg BUILD_DATE=$(date -u +'%Y-%m-%dT%H:%M:%SZ') \
    --build-arg VCS_REF=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown") \
    -t "${IMAGE_NAME}:${IMAGE_TAG}" \
    -f docker/protheus/Dockerfile \
    .

# Limpar
rm -rf "$BUILD_CTX"

echo "✅ Imagem construída: ${IMAGE_NAME}:${IMAGE_TAG}"
echo ""
echo "Para usar:"
echo "  docker run -d --name protheus-custom ${IMAGE_NAME}:${IMAGE_TAG}"
echo "  docker exec protheus-custom bash -c 'cd /totvs/protheus12.1.2510/protheus/bin/appserver && ./appsrvlinux -daemon'"
