package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/advpl/compiler/pkg/vm"
	"github.com/advpl/compiler/pkg/webui"
)

// MSDIALOG com TTimer pelo protocolo do advplc serve: o spec traz o timer,
// cada {"action":"timer"} roda o bloco e volta a tela com o GET que o bloco
// mudou; no 4º tique oDlg:End() fecha (evento msdialogclose).
func TestTTimerPontaAPonta(t *testing.T) {
	bc, err := loadAndCompile("testdata/ttimer_e2e.prw", &Options{})
	if err != nil {
		t.Fatal(err)
	}
	srv := webui.New("ttimer_e2e.prw", func(ui *webui.Provider, console *webui.OutWriter) error {
		v := vm.NewVM(bc, true)
		v.SetUIProvider(ui)
		v.SetOutputWriter(console)
		_, err := v.Run()
		return err
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/events?s=tt")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	type ev struct {
		Type string          `json:"type"`
		ID   int             `json:"id"`
		Text string          `json:"text"`
		Data json.RawMessage `json:"data"`
	}
	evs := make(chan ev, 64)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for sc.Scan() {
			var e ev
			if l := sc.Text(); strings.HasPrefix(l, "data: ") && json.Unmarshal([]byte(strings.TrimPrefix(l, "data: ")), &e) == nil {
				evs <- e
			}
		}
	}()
	proximo := func(tipo string) ev {
		t.Helper()
		for {
			select {
			case e := <-evs:
				if e.Type == tipo {
					return e
				}
			case <-time.After(10 * time.Second):
				t.Fatalf("evento %s não chegou", tipo)
			}
		}
	}
	type spec struct {
		Rows   [][]struct{ Name, Value string } `json:"rows"`
		Timers []struct{ Index, Interval int }  `json:"timers"`
	}
	for i := 1; i <= 4; i++ {
		e := proximo("msdialog")
		var s spec
		if err := json.Unmarshal(e.Data, &s); err != nil {
			t.Fatal(err)
		}
		if len(s.Timers) != 1 || s.Timers[0].Interval != 300 {
			t.Fatalf("tique %d: timers %+v", i, s.Timers)
		}
		if want := "tique " + strconv.Itoa(i-1); i > 1 && s.Rows[0][0].Value != want {
			t.Fatalf("tique %d: GET %q, quero %q", i, s.Rows[0][0].Value, want)
		}
		res, _ := json.Marshal(`{"action":"timer","index":0,"data":{"cHora":"` + s.Rows[0][0].Value + `"}}`)
		r, err := http.Post(ts.URL+"/reply?s=tt", "application/json", strings.NewReader(`{"id":`+strconv.Itoa(e.ID)+`,"result":`+string(res)+`}`))
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
	}
	proximo("msdialogclose")
	for {
		if e := proximo("output"); e.Text == "fim 4" {
			return
		}
	}
}
