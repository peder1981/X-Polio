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
cd "$(dirname "$0")"
echo "Building 3 chat peers..."
advplc build chat.prw -o chat-peer-1
advplc build chat.prw -o chat-peer-2
advplc build chat.prw -o chat-peer-3
echo "Built: chat-peer-1, chat-peer-2, chat-peer-3"
chmod +x chat-peer-*
