// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package db

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// areaState é o estado por área de trabalho dos engines SQL locais: a
// posição de cada alias (para voltar a ele no mesmo registro, com os dados
// relidos do banco) e a ordem do SIX selecionada (DbSetOrder).
type areaState struct {
	mu    sync.Mutex
	pos   map[string]areaPos
	order map[string]string
	snaps map[string]*areaSnap            // buffer de cada área fora da corrente
	keys  map[string]map[string][]string // chave registrada (AddIndex/IndRegua): alias -> ordem -> termos
}

// setKey registra a chave de uma ordem da área, fora do SIX (índice de
// tabela temporária, IndRegua). parts nil apaga as chaves da área.
func (a *areaState) setKey(alias, ordem string, parts []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if parts == nil {
		delete(a.keys, alias)
		return
	}
	if a.keys == nil {
		a.keys = map[string]map[string][]string{}
	}
	if a.keys[alias] == nil {
		a.keys[alias] = map[string][]string{}
	}
	a.keys[alias][ordem] = parts
}

// customKey: a chave registrada da ordem corrente da área (nil: SIX/natural).
func (a *areaState) customKey(alias string) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.keys[alias][a.order[alias]]
}

// sortByKey põe os registros na ordem da chave (navegação do índice),
// mantendo o registro corrente; devolve a nova posição dele.
func sortByKey(records []map[string]advplrt.Value, parts []string, current int) int {
	if len(parts) == 0 {
		return current
	}
	var cur map[string]advplrt.Value
	if current >= 0 && current < len(records) {
		cur = records[current]
	}
	sort.SliceStable(records, func(i, j int) bool { return keyOf(records[i], parts) < keyOf(records[j], parts) })
	for i, r := range records {
		if sameRecord(r, cur) {
			return i
		}
	}
	return current
}

func sameRecord(a, b map[string]advplrt.Value) bool {
	if a == nil || b == nil {
		return false
	}
	ra, ok1 := a["R_E_C_N_O_"].(*advplrt.NumberValue)
	rb, ok2 := b["R_E_C_N_O_"].(*advplrt.NumberValue)
	if ok1 && ok2 {
		return ra.Val == rb.Val
	}
	return fmt.Sprintf("%p", a) == fmt.Sprintf("%p", b)
}

// areaSnap é o buffer de uma área de trabalho: registros carregados,
// posição e o estado de RecLock/Append. Com gravação pendente (RecLock sem
// MsUnlock) ele volta sempre ao selecionar a área — recarregar do banco
// apagaria os FieldPut ainda não gravados.
type areaSnap struct {
	columns   []columnInfo
	records   []map[string]advplrt.Value
	current   int
	locked    bool
	inserting bool
}

func (a *areaState) keep(alias string, s *areaSnap) {
	if alias == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.snaps == nil {
		a.snaps = map[string]*areaSnap{}
	}
	a.snaps[alias] = s
}

// take devolve o buffer guardado da área: sempre quando há gravação
// pendente; os demais só com cached (troca implícita, ALIAS->CAMPO).
func (a *areaState) take(alias string, cached bool) *areaSnap {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.snaps[alias]
	delete(a.snaps, alias)
	if s == nil || !(cached || s.locked || s.inserting) {
		return nil
	}
	return s
}

// dropClean descarta os buffers sem gravação pendente: depois de um SQL
// direto (Exec) ou rollback, os registros guardados podem estar velhos.
func (a *areaState) dropClean() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for k, s := range a.snaps {
		if !s.locked && !s.inserting {
			delete(a.snaps, k)
		}
	}
}

type areaPos struct {
	recno float64 // R_E_C_N_O_ do registro corrente
	idx   int     // posição, quando a tabela não tem R_E_C_N_O_
	eof   bool
}

// save guarda a posição corrente do alias que está saindo.
func (a *areaState) save(alias string, records []map[string]advplrt.Value, current int) {
	if alias == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pos == nil {
		a.pos = map[string]areaPos{}
	}
	p := areaPos{idx: current, eof: current < 0 || current >= len(records)}
	if !p.eof {
		if n, ok := records[current]["R_E_C_N_O_"].(*advplrt.NumberValue); ok {
			p.recno = n.Val
		}
	}
	a.pos[alias] = p
}

// restore devolve a posição a usar no alias que está entrando: o mesmo
// registro (pelo R_E_C_N_O_), EOF se estava em EOF, topo se é a primeira vez.
func (a *areaState) restore(alias string, records []map[string]advplrt.Value) int {
	a.mu.Lock()
	p, ok := a.pos[alias]
	a.mu.Unlock()
	switch {
	case !ok:
		return 0
	case p.eof:
		return len(records)
	case p.recno > 0:
		for i, r := range records {
			if n, ok := r["R_E_C_N_O_"].(*advplrt.NumberValue); ok && n.Val == p.recno {
				return i
			}
		}
		return len(records) // registro sumiu (apagado por SQL): EOF
	case p.idx < len(records):
		return p.idx
	}
	return len(records)
}

func (a *areaState) setOrder(alias, ordem string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.order == nil {
		a.order = map[string]string{}
	}
	a.order[alias] = ordem
}

func (a *areaState) orderOf(alias string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.order[alias]
}

// sixKey lê a expressão da chave (SIX.CHAVE) do alias na ordem. A tabela
// física pode ter o sufixo de empresa (SB1010): o SIX é pelo alias de 3.
func sixKey(r sqlRunner, ph func(int) string, alias, ordem string) []string {
	if ordem == "" {
		return nil
	}
	cands := []string{alias}
	if len(alias) > 3 {
		cands = append(cands, alias[:3])
	}
	for _, a := range cands {
		var chave string
		q := fmt.Sprintf("SELECT CHAVE FROM SIX WHERE INDICE = %s AND ORDEM = %s", ph(1), ph(2))
		if err := r.QueryRow(q, a, ordem).Scan(&chave); err == nil && strings.TrimSpace(chave) != "" {
			return strings.Split(strings.ToUpper(strings.ReplaceAll(chave, " ", "")), "+")
		}
	}
	return nil
}

// keyOf monta o valor da chave do registro. Termos: CAMPO, DTOS(CAMPO),
// STR(CAMPO[,n[,d]]) — os que aparecem nas chaves do SIX.
func keyOf(rec map[string]advplrt.Value, parts []string) string {
	var b strings.Builder
	for _, p := range parts {
		campo, fn := p, ""
		if i := strings.Index(p, "("); i > 0 && strings.HasSuffix(p, ")") {
			fn, campo = p[:i], strings.Split(p[i+1:len(p)-1], ",")[0]
		}
		x := rec[campo]
		switch fn {
		case "STR":
			b.WriteString(fmt.Sprintf("%10s", advplrt.ToString(x)))
		default: // campo puro e DTOS: datas ficam gravadas como AAAAMMDD
			if x != nil && !advplrt.IsNil(x) {
				b.WriteString(advplrt.ToString(x))
			}
		}
	}
	return b.String()
}

// seekIndexed: o primeiro registro (na ordem da chave) cuja chave começa
// por key; ok=false sem índice conhecido (o chamador usa a busca antiga).
func seekIndexed(records []map[string]advplrt.Value, parts []string, key string) (idx int, found, ok bool) {
	if len(parts) == 0 {
		return 0, false, false
	}
	// ponytail: varredura O(n) por seek sobre os registros em memória; índice
	// ordenado por área quando houver tabela grande o bastante para pesar.
	best, bestKey := -1, ""
	for i, r := range records {
		if d, ok := r["D_E_L_E_T_"]; ok && advplrt.ToString(d) == "*" {
			continue
		}
		k := keyOf(r, parts)
		if strings.HasPrefix(k, key) && (best < 0 || k < bestKey) {
			best, bestKey = i, k
		}
	}
	if best < 0 {
		return len(records), false, true
	}
	return best, true, true
}
