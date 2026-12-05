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

# Entry point para container Protheus

set -e

APPSERVER_PATH=/totvs/protheus12.1.2510/bin
APO_PATH=/totvs/protheus12.1.2510/apo
DATA_PATH=/totvs/protheus12.1.2510/protheus_data

# Criar diretórios
mkdir -p ${DATA_PATH} ${APO_PATH}

# Copiar INI para o local correto
cat > ${APPSERVER_PATH}/appserver.ini << 'INIEOF'
[environment]
SourcePath=/totvs/protheus12.1.2510/apo
RootPath=/totvs/protheus12.1.2510/protheus_data
StartPath=/system/
RpoCustom=/totvs/protheus12.1.2510/apo/custom.rpo
x2_path=
RpoDb=top
RpoLanguage=multi
RpoVersion=120
LocalFiles=CTREE
Trace=0
localdbextension=.dtc
StartSysInDB=1
consolelog=1
topmemomega=50

[Drivers]
Active=TCP

[TCP]
TYPE=TCPIP
Port=3999

[Service]
Name=protheus1212510
DisplayName=Aquele-Que-Não-Deve-Ser-Nomeado Protheus 12.1.2510

[LICENSECLIENT]
server=license-server
port=5555

[TM1]
Company=99
Branch=01
Rpo=custom.rpo
INIEOF

# Copiar tttm120.rpo para custom.rpo como padrão
if [ ! -f ${APO_PATH}/custom.rpo ]; then
    cp ${APO_PATH}/tttm120.rpo ${APO_PATH}/custom.rpo 2>/dev/null || true
fi

# Mudar para o diretório do appserver
cd ${APPSERVER_PATH}

# Se houver argumento, executar
if [ "$1" != "sleep" ]; then
    export LD_LIBRARY_PATH=.
    exec "$@"
fi

# Modo padrão
exec "$@"
