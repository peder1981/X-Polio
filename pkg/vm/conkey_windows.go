//go:build windows

package vm

import (
	"os"
	"time"
)

// conKeyStdin inicia (uma vez por VM) um goroutine que drena os.Stdin byte
// a byte para um canal — não há select/poll portável no Windows, então o
// ConKey consome esse canal. ATENÇÃO: depois do primeiro ConKey, esse
// gobbler fica consumindo o stdin para sempre — misturar ConIn e ConKey no
// mesmo programa no Windows perde o que o ConIn esperaria ler (mesma
// limitação documentada no Unix, onde o ConKey lê o fd direto).
func (v *VM) conKeyStdin() chan byte {
	if v.conKeyCh == nil {
		ch := make(chan byte, 256)
		v.conKeyCh = ch
		go func() {
			var b [1]byte
			for {
				n, err := os.Stdin.Read(b[:])
				if n > 0 {
					ch <- b[0]
				}
				if err != nil {
					close(ch)
					return
				}
			}
		}()
	}
	return v.conKeyCh
}

// conKeyWaitMore é o equivalente Windows de conkey_unix.go: recebe um byte
// do canal do gobbler (com timeout opcional) e o anexa a conKeyPending.
func (v *VM) conKeyWaitMore(wait time.Duration) conKeyStatus {
	ch := v.conKeyStdin()
	if wait < 0 {
		b, ok := <-ch
		if !ok {
			return conKeyEOF
		}
		v.conKeyPending = append(v.conKeyPending, b)
		return conKeyData
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case b, ok := <-ch:
		if !ok {
			return conKeyEOF
		}
		v.conKeyPending = append(v.conKeyPending, b)
		return conKeyData
	case <-timer.C:
		return conKeyTimeout
	}
}
