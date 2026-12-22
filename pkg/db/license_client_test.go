package db

import (
	"bytes"
	"encoding/hex"
	"os"
	"testing"
	"time"
)

// Vetores capturados no proxy entre o AppServer e o License Server do Docker
// (22/12/2026): LockByName("XPLNOMEA", .F., .F.) e a resposta de sucesso.
const (
	lsGoldenLock  = "21ab3d000000330000000100060004000000" + "4350313258504c4e4f4d454100" + "433137322e31382e302e3500" + "4e0000000000000000" + "4e0000000000b89a40"
	lsGoldenReply = "21ab180000000e00000001006ec1014e000000000000f03f"
	lsGoldenStr   = "21ab170000000d00000001006ec10143303030303130" + "00"
	lsGoldenFalse = "21ab110000000700000001006ec1014c00"
)

func TestLicenseEncodeComoOAppServer(t *testing.T) {
	b, err := lsEncode(lsCmdLockName, []any{"P12XPLNOMEA", "172.18.0.5", 0.0, 1710.0}, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(b); got != lsGoldenLock {
		t.Fatalf("frame\n got %s\nwant %s", got, lsGoldenLock)
	}
	hello, _ := lsEncode(lsCmdHello, nil, false)
	if got := hex.EncodeToString(hello); got != "21ab0e00000004000000010"+"00b00" {
		t.Fatalf("hello %s", got)
	}
}

func TestLicenseDecodeResposta(t *testing.T) {
	for _, c := range []struct {
		hex  string
		want any
	}{{lsGoldenReply, 1.0}, {lsGoldenStr, "000010"}, {lsGoldenFalse, false}} {
		b, _ := hex.DecodeString(c.hex)
		v, err := lsDecodeReply(b)
		if err != nil || len(v) != 1 || v[0] != c.want {
			t.Fatalf("%s: %v %v", c.hex, v, err)
		}
	}
}

func TestLicenseHelloLayout(t *testing.T) {
	b := lsHello("172.18.0.5", 1697)
	if len(b) != 192 || !bytes.HasPrefix(b, []byte("--ADVANCEDPR--\x00\x05")) {
		t.Fatalf("hello %x", b[:16])
	}
	want, _ := hex.DecodeString("3230323130333234313033333137000000050131" + "37322e31382e302e35")
	if !bytes.Equal(b[0x73:0x73+len(want)], want) || hex.EncodeToString(b[0xbc:]) != "a1060000" {
		t.Fatalf("hello %x", b[0x70:])
	}
}

// TestLicenseServerReal: duas sessões do X-Polio contra o License Server de
// verdade (ADVPP_LICENSE_SERVER=host:porta). Só usa nomes/chaves XPL.
func TestLicenseServerReal(t *testing.T) {
	addr := os.Getenv("ADVPP_LICENSE_SERVER")
	if addr == "" || os.Getenv("ADVPP_LICENSE_IT") != "1" {
		t.Skip("defina ADVPP_LICENSE_IT=1 e ADVPP_LICENSE_SERVER=host:porta")
	}
	a, err := DialLicenseServer(addr, 0, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := DialLicenseServer(addr, 1, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	nome := "XPLGOTESTE"
	if ok, err := a.LockName(nome); err != nil || !ok {
		t.Fatalf("A lock: %v %v", ok, err)
	}
	if ok, err := a.LockName(nome); err != nil || !ok {
		t.Fatalf("A lock de novo (mesma sessão): %v %v", ok, err)
	}
	if ok, err := b.LockName(nome); err != nil || ok {
		t.Fatalf("B travou o nome de A: %v %v", ok, err)
	}
	if ok, err := a.UnlockName(nome); err != nil || !ok {
		t.Fatalf("A unlock: %v %v", ok, err)
	}
	if ok, err := b.LockName(nome); err != nil || !ok {
		t.Fatalf("B depois: %v %v", ok, err)
	}
	b.UnlockName(nome)

	chave := "XPLGOCHAVE" // fixa: o License Server não tem comando para apagar chave
	if rc, err := a.CreateNum(chave, "000010"); err != nil || (rc != 0 && rc != -12) {
		t.Fatalf("create: %d %v", rc, err)
	}
	if rc, _ := b.CreateNum(chave, "000050"); rc != -12 {
		t.Fatalf("create repetido: %d", rc)
	}
	n1, ok1, _ := a.GetNum(chave)
	n2, ok2, _ := b.GetNum(chave)
	if !ok1 || !ok2 || n1 == n2 {
		t.Fatalf("números %q %q", n1, n2)
	}
	if rc, err := a.RollBackNum(chave, n1); err != nil || rc != 0 {
		t.Fatalf("rollback %d %v", rc, err)
	}
	n3, _, _ := b.GetNum(chave)
	if n3 != n1 {
		t.Fatalf("depois do rollback: %q, esperava %q", n3, n1)
	}
	b.RollBackNum(chave, n3)
	b.RollBackNum(chave, n2)
	if _, ok, _ := a.GetNum("XPLGOSEMCHAVE"); ok {
		t.Fatal("chave inexistente devolveu número")
	}

	// sessão que cai sem UnlockName: o License Server solta a trava dela
	c, err := DialLicenseServer(addr, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := c.LockName(nome); !ok {
		t.Fatal("C não travou")
	}
	c.Close()
	var ok bool
	for i := 0; i < 20 && !ok; i++ {
		time.Sleep(100 * time.Millisecond)
		ok, _ = b.LockName(nome)
	}
	if !ok {
		t.Fatal("trava da sessão fechada não foi solta")
	}
	b.UnlockName(nome)
}

// Conexão que cai no meio de uma chamada encerra a sessão (Broken): o
// servidor já soltou as travas dela e o fluxo ficou sem sincronia.
func TestLicenseSessaoQueCai(t *testing.T) {
	fake, err := NewFakeLicenseServer()
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	c, err := DialLicenseServer(fake.Addr(), 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if ok, err := c.LockName("XPLQ"); err != nil || !ok || c.Broken() {
		t.Fatalf("lock: %v %v", ok, err)
	}
	fake.DropOn(lsCmdGetNum)
	if _, _, err := c.GetNum("XPLK"); err == nil || !c.Broken() {
		t.Fatalf("GetNum com queda: %v broken=%v", err, c.Broken())
	}
	if _, err := c.UnlockName("XPLQ"); err == nil {
		t.Fatal("sessão encerrada aceitou chamada")
	}
	if fake.Count(lsCmdGetNum) != 1 {
		t.Fatalf("GetNum executado %d vezes", fake.Count(lsCmdGetNum))
	}
}
