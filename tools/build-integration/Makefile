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

.PHONY: hook decrypt clean help

HOOK_DIR := ../rpo-live-inspect/rpo_key_hook
HOOK_SO  := $(HOOK_DIR)/rpo_key_hook.so
KEYS     := /tmp/rpo_keys_export.json

help:
	@echo "RPO capture & decrypt workflow (ver docs/BUILD-INTEGRATION.md)"
	@echo ""
	@echo "  make hook                                   - compila rpo_key_hook.so"
	@echo "  make decrypt RPO=custom.rpo                 - decodifica RPO com a ultima captura"
	@echo "  make clean                                  - remove arquivos gerados"
	@echo ""
	@echo "Pra capturar, rode o appserver sob o hook diretamente:"
	@echo "  LD_PRELOAD=$(HOOK_SO) ./appsrvlinux -compile -env=P12 -files=f.prw -includes=/protheus12/apo"
	@echo "(precisa LD_LIBRARY_PATH=. e -env=/-includes= corretos, ver troubleshooting no doc)"

hook: $(HOOK_SO)

$(HOOK_SO):
	$(MAKE) -C $(HOOK_DIR)

decrypt: hook
	@if [ -z "$(RPO)" ]; then \
		echo "Uso: make decrypt RPO=custom.rpo  (usa a captura mais recente em $(KEYS))"; \
		exit 1; \
	fi
	@if [ ! -f "$(KEYS)" ]; then \
		echo "Nenhuma captura em $(KEYS) — rode o appserver sob LD_PRELOAD=$(HOOK_SO) primeiro."; \
		exit 1; \
	fi
	go run ../../cmd/advplc rpo decrypt "$(RPO)" "$(KEYS)"

clean:
	rm -f $(HOOK_SO) $(KEYS)
	@echo "[build-integration] limpo"
