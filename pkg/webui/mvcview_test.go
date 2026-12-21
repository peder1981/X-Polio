package webui

import (
	"testing"
	"time"
)

// MVCView manda o spec ao browser como evento "mvcview" e devolve a ação
// que o browser responde no /reply.
func TestMVCViewEventoEResposta(t *testing.T) {
	s := newSession()
	p := &Provider{s}
	got := make(chan string, 1)
	go func() { got <- string(p.MVCView([]byte(`{"title":"x"}`))) }()
	var ev event
	select {
	case ev = <-s.events:
	case <-time.After(2 * time.Second):
		t.Fatal("evento não enviado")
	}
	if ev.Type != "mvcview" || string(ev.Data) != `{"title":"x"}` {
		t.Fatalf("evento %q %s", ev.Type, ev.Data)
	}
	s.reply(ev.ID, `{"action":"ok"}`)
	select {
	case r := <-got:
		if r != `{"action":"ok"}` {
			t.Fatalf("resposta %q", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("MVCView não devolveu a resposta")
	}
}
