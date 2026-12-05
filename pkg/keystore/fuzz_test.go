package keystore

// fuzz_test.go — Go fuzz sobre o parse do key file v2 (design §7).
// Contrato: bytes arbitrários nunca panicam openKeyFileV2.
//
// CUIDADO (já verificado no código): kdf.time/memory_mb/threads vêm do
// arquivo e controlam o custo do Argon2id — openKeyFileV2 aplica o cap
// anti-DoS (time∈[1,10], memory_mb∈[1,4096]) ANTES de qualquer derivação.
// Mas params dentro do cap ainda são caros (até ~40 GB·iter): o fuzz
// pré-filtra entradas com KDF válido mas acima de um teto pequeno —
// estrutura e validação continuam cobertas, a derivação cara é pulada.

import (
	"encoding/json"
	"testing"
)

// Teto de custo do Argon2id aceito durante o fuzz: params dentro do cap
// do formato mas acima disso são rejeitados cedo (pulam o KDF). 32 MB × 1
// iteração ≈ ~30 ms por execução — caro o suficiente para exercitar o
// caminho completo, barato o bastante para o fuzzer rodar.
const (
	fuzzKDFMaxMemoryMB = 32
	fuzzKDFMaxTime     = 3
)

func FuzzKeyFile(f *testing.F) {
	f.Add([]byte(`{"version":2,"kind":"signature-private","algorithm":"Ed25519","public_key":"cGs="}`))
	f.Add([]byte(`{"version":1,"kind":"signature-private","algorithm":"Ed25519","public_key":"cGs=","private_key":"cGs="}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"version":2,"kind":"signature-private","algorithm":"Ed25519","public_key":"cGs=","kdf":{"name":"argon2id","salt":"AAAA","time":99,"memory_mb":99999,"threads":1}}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		// Pré-parse barato: se o KDF declara params válidos (dentro do
		// cap do formato) mas acima do teto do fuzz, a derivação é pulada
		// — openKeyFileV2 aceitaria o arquivo e gastaria segundos/GB.
		var probe keyFileV2
		if err := json.Unmarshal(data, &probe); err == nil && probe.KDF != nil {
			k := probe.KDF
			dentroCap := k.Name == kdfNameArgon2id &&
				k.Time >= kdfMinTime && k.Time <= kdfMaxTime &&
				k.MemoryMB >= kdfMinMemoryMB && k.MemoryMB <= kdfMaxMemoryMB &&
				k.Threads >= 1
			if dentroCap && (k.MemoryMB > fuzzKDFMaxMemoryMB || k.Time > fuzzKDFMaxTime) {
				return
			}
		}
		// Erro esperado para quase todo input — o contrato é não panic.
		// Passphrase fixa: seeds com KDF barato chegam até o AEAD open.
		_, _ = openKeyFileV2(data, kindSigPrivate, &OpenOptions{Passphrase: []byte("fuzz-pass")})
	})
}
