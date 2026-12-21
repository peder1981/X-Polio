package webui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDeliverFileManda(t *testing.T) {
	s := &session{events: make(chan event, 1), quit: make(chan struct{})}
	f := filepath.Join(t.TempDir(), "rel.xml")
	os.WriteFile(f, []byte("<x/>"), 0o644)
	if err := (&Provider{s: s}).DeliverFile(f); err != nil {
		t.Fatal(err)
	}
	ev := <-s.events
	var d struct {
		Name    string
		Content []byte
	}
	json.Unmarshal(ev.Data, &d)
	if ev.Type != "download" || d.Name != "rel.xml" || string(d.Content) != "<x/>" {
		t.Fatalf("evento %+v %+v", ev, d)
	}
}
