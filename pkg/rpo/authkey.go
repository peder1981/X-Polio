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

package rpo

// authkey.go — leitura e validação do arquivo de autorização de compilação
// do Protheus (`.aut`, formato legado, pré-Harpia). É um INI simples:
//
//	[AUTHORIZATION]
//	ID=3035-E65A
//	GENERATION=02/06/2008
//	VALIDATION=31/08/2107
//	PERMISSION=1
//	KEY=...
//
// O que isto FAZ: lê os campos (texto puro no próprio arquivo), confere que
// estão presentes, que as datas são válidas (dd/mm/aaaa) e se a data de hoje
// está dentro de GENERATION..VALIDATION, e expõe PERMISSION.
//
// O que isto NÃO faz: NÃO confere criptograficamente se KEY é uma chave
// autêntica emitida pela Aquele-Que-Não-Deve-Ser-Nomeado (isso exigiria o algoritmo de validação do
// AppServer) nem gera chave alguma. É um utilitário informativo: o advplc
// compila para bytecode próprio e não aplica a autorização da Aquele-Que-Não-Deve-Ser-Nomeado.
//
// KEY é credencial: quem imprime decide se mascara (padrão) ou revela.

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// AuthKey são os campos de um arquivo .aut de autorização de compilação.
type AuthKey struct {
	ID         string // identificador da autorização (ex.: 3035-E65A)
	Generation string // data de geração, como no arquivo (dd/mm/aaaa)
	Validation string // data de expiração, como no arquivo (dd/mm/aaaa)
	Permission int    // 1 = pode sobrescrever fontes padrão Aquele-Que-Não-Deve-Ser-Nomeado; 0 = não
	Key        string // chave emitida pela Aquele-Que-Não-Deve-Ser-Nomeado (credencial)
}

const autDateLayout = "02/01/2006" // dd/mm/aaaa

// ParseAuthFile lê e faz o parse de um arquivo .aut. Não valida datas nem
// expiração — para isso use Validate. Erra se faltar campo obrigatório ou se
// PERMISSION não for inteiro.
func ParseAuthFile(path string) (*AuthKey, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	fields := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text()) // TrimSpace também remove o \r do CRLF
		if line == "" || strings.HasPrefix(line, "[") || strings.HasPrefix(line, ";") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		fields[strings.ToUpper(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	a := &AuthKey{
		ID:         fields["ID"],
		Generation: fields["GENERATION"],
		Validation: fields["VALIDATION"],
		Key:        fields["KEY"],
	}
	for _, req := range []struct{ name, val string }{
		{"ID", a.ID}, {"GENERATION", a.Generation},
		{"VALIDATION", a.Validation}, {"KEY", a.Key},
	} {
		if req.val == "" {
			return nil, fmt.Errorf("campo %s ausente ou vazio em %s", req.name, path)
		}
	}
	permStr, ok := fields["PERMISSION"]
	if !ok {
		return nil, fmt.Errorf("campo PERMISSION ausente em %s", path)
	}
	p, err := strconv.Atoi(permStr)
	if err != nil {
		return nil, fmt.Errorf("PERMISSION invalido (%q) em %s", permStr, path)
	}
	a.Permission = p
	return a, nil
}

// Validate confere que as datas fazem o parse e que `now` cai no intervalo
// [GENERATION, VALIDATION] (inclusivo, comparado por dia). Retorna erro
// descritivo se estiver fora de validade ou com data malformada.
func (a *AuthKey) Validate(now time.Time) error {
	gen, err := time.Parse(autDateLayout, a.Generation)
	if err != nil {
		return fmt.Errorf("GENERATION invalida (%q): esperado dd/mm/aaaa", a.Generation)
	}
	val, err := time.Parse(autDateLayout, a.Validation)
	if err != nil {
		return fmt.Errorf("VALIDATION invalida (%q): esperado dd/mm/aaaa", a.Validation)
	}
	today := now.UTC().Truncate(24 * time.Hour)
	if today.Before(gen) {
		return fmt.Errorf("autorizacao ainda nao vale: GENERATION %s e futura", a.Generation)
	}
	if today.After(val) {
		return fmt.Errorf("autorizacao expirada em %s", a.Validation)
	}
	return nil
}

// CanOverwriteStandard diz se PERMISSION autoriza sobrescrever fontes padrão
// da Aquele-Que-Não-Deve-Ser-Nomeado (PERMISSION=1).
func (a *AuthKey) CanOverwriteStandard() bool { return a.Permission == 1 }

// MaskedKey devolve a KEY encurtada para exibição segura (não vaza a
// credencial em log/paste): primeiros 4 e últimos 2 caracteres.
func (a *AuthKey) MaskedKey() string {
	k := a.Key
	if len(k) <= 6 {
		return strings.Repeat("*", len(k))
	}
	return k[:4] + "…" + k[len(k)-2:]
}

// yyyymmdd converte dd/mm/aaaa para aaaammdd (formato das settings do VS Code
// advpl.authorization_generation/validation). Devolve "" se não parsear.
func yyyymmdd(ddmmaaaa string) string {
	t, err := time.Parse(autDateLayout, ddmmaaaa)
	if err != nil {
		return ""
	}
	return t.Format("20060102")
}

// VSCodeSettings devolve o mapeamento para as settings da extensão oficial
// (advpl.authorization_*). O valor de authorization_code é a KEY real — é
// credencial; quem chama decide se imprime.
func (a *AuthKey) VSCodeSettings() map[string]string {
	return map[string]string{
		"advpl.authorization_code":       a.Key,
		"advpl.authorization_generation": yyyymmdd(a.Generation),
		"advpl.authorization_validation": yyyymmdd(a.Validation),
		"advpl.authorization_permission": strconv.Itoa(a.Permission),
	}
}
