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

set -e

PROTHEUS_SRC="/home/peder/Aquele-Que-Não-Deve-Ser-Nomeado Linha - Protheus"
DOCKER_CTX="/tmp/protheus-docker-ctx"
IMAGE_NAME="protheus-compile-custom"
IMAGE_TAG="12.1.2510-custom"

echo "=== Preparando contexto de build ==="
rm -rf "$DOCKER_CTX"
mkdir -p "$DOCKER_CTX"

# Copiar arquivos do Protheus
echo "Copiando Protheus..."
cp -r "$PROTHEUS_SRC/protheus" "$DOCKER_CTX/"

# Copiar scripts Docker
echo "Copiando scripts..."
mkdir -p "$DOCKER_CTX/docker/protheus"
mkdir -p "$DOCKER_CTX/docker/scripts"
cp "/home/peder/Projetos/AdvPP-unstable/docker/protheus/Dockerfile" "$DOCKER_CTX/docker/protheus/"
cp "/home/peder/Projetos/AdvPP-unstable/docker/scripts/entrypoint.sh" "$DOCKER_CTX/docker/scripts/"

# Construir
echo "Construindo imagem..."
cd "$DOCKER_CTX"
docker build \
    -t "${IMAGE_NAME}:${IMAGE_TAG}" \
    -f docker/protheus/Dockerfile \
    .

# Limpar
rm -rf "$DOCKER_CTX"

echo ""
echo "✅ Imagem construída: ${IMAGE_NAME}:${IMAGE_TAG}"
