package vm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A ponte leva as variáveis Private/Public visíveis (as que atravessam:
// número, texto, lógico, data, array) e a área corrente; a função no
// Protheus enxerga e altera, e os valores alterados voltam ao X-Polio.
// Bloco de código e objeto ficam de fora sem erro.
func TestLeva7PonteLevaContexto(t *testing.T) {
	var req struct {
		Privados map[string]any `json:"privados"`
		Area     map[string]any `json:"area"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&req)
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "ret": "ok",
			"privados": map[string]any{"NTOTAL": 99.5, "ACOLS": []any{[]any{"B", 2.0}}, "CNOVA": "x"}})
	}))
	defer srv.Close()
	t.Setenv("ADVPP_PROTHEUS_REST", srv.URL)
	out := rodaComBanco(t, `
User Function T()
    Private nTotal := 10
    Private aCols := {{"A", 1}}
    Private bBloco := {|| 1}
    Private oObj := JsonObject():New()
    ConOut(MaFisRetXP())
    ConOut(cValToChar(nTotal) + "|" + aCols[1][1] + cValToChar(aCols[1][2]) + "|" + Type("cNova"))
Return
`)
	if out != "ok\n99.5|B2|U" {
		t.Fatalf("obtido %q", out)
	}
	b, _ := json.Marshal(req.Privados)
	if string(b) != `{"ACOLS":[["A",1]],"NTOTAL":10}` {
		t.Fatalf("privados enviados %s", b)
	}
}

// A área corrente vai junto (alias e registro); se a função no Protheus
// mover o registro, a área do X-Polio acompanha.
func TestLeva7PonteLevaArea(t *testing.T) {
	var req struct {
		Area map[string]any `json:"area"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&req)
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "ret": nil,
			"area": map[string]any{"alias": "ZZP", "recno": 3.0}})
	}))
	defer srv.Close()
	t.Setenv("ADVPP_PROTHEUS_REST", srv.URL)
	out := rodaComBanco(t, `
User Function T()
    TCSqlExec("CREATE TABLE ZZP (ZZ_COD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)")
    TCSqlExec("INSERT INTO ZZP (ZZ_COD) VALUES ('A'), ('B'), ('C')")
    DbUseArea(.T., "TOPCONN", "ZZP", "ZZP", .T., .F.)
    DbGoto(2)
    MaFisRetXP()
    ConOut(cValToChar(Recno()) + "|" + ZZP->ZZ_COD)
Return
`)
	if out != "3|C" {
		t.Fatalf("obtido %q", out)
	}
	if req.Area["alias"] != "ZZP" || req.Area["recno"] != 2.0 {
		t.Fatalf("área enviada %v", req.Area)
	}
}
