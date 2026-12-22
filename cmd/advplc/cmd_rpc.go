package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/advpl/compiler/pkg/vm"
)

// advplc rpc <fonte|pasta> [--port 1234] [--addr 127.0.0.1] --allow F1,F2
//
// Servidor RPC do X-Polio: atende o RpcConnect/CallProc de outro X-Polio
// (POST /xpolio/chamada, o mesmo contrato da ponte XPOLIOPONTE do
// Protheus). Só as funções de --allow (ou ADVPP_RPC_ALLOW) podem ser
// chamadas; sem lista o servidor não sobe. Por padrão ouve só em
// 127.0.0.1: para outra máquina, --addr 0.0.0.0, de preferência com
// --tls-cert/--tls-key e ADVPP_RPC_USER/ADVPP_RPC_PASS.
func rpcServidor(args []string) (*http.Server, *Options, error) {
	if len(args) < 1 || strings.HasPrefix(args[0], "-") {
		return nil, nil, errors.New("uso: advplc rpc <fonte|pasta> [--port 1234] [--addr 127.0.0.1] --allow F1,F2")
	}
	allow, addr := os.Getenv("ADVPP_RPC_ALLOW"), "127.0.0.1"
	var resto []string
	for i := 1; i < len(args); i++ {
		switch {
		case args[i] == "--allow" && i+1 < len(args):
			allow = args[i+1]
			i++
		case args[i] == "--addr" && i+1 < len(args):
			addr = args[i+1]
			i++
		default:
			resto = append(resto, args[i])
		}
	}
	var lista []string
	for _, f := range strings.Split(allow, ",") {
		if f = strings.TrimSpace(f); f != "" {
			lista = append(lista, f)
		}
	}
	if len(lista) == 0 {
		return nil, nil, errors.New("advplc rpc: informe as funções permitidas em --allow (ou ADVPP_RPC_ALLOW)")
	}
	opts := parseOptions(resto)
	bc, err := loadAndCompile(args[0], opts)
	if err != nil {
		return nil, nil, err
	}
	v := vm.NewVM(bc, false)
	attachDatabase(v, opts)
	port := opts.port
	if port == "" {
		port = "1234"
	}
	return &http.Server{
		Addr:              net.JoinHostPort(addr, port),
		Handler:           v.RPCHandler(lista),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,  // corpo lento não prende a conexão
		IdleTimeout:       120 * time.Second, // sem WriteTimeout: a função remota pode demorar
	}, opts, nil
}

func cmdRPC(args []string) error {
	srv, opts, err := rpcServidor(args)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "advplc rpc: ouvindo em %s\n", srv.Addr)
	if opts.tlsCert == "" && opts.tlsKey == "" {
		return srv.ListenAndServe()
	}
	if opts.tlsCert == "" || opts.tlsKey == "" {
		return errors.New("--tls-cert e --tls-key devem ser informados juntos")
	}
	return srv.ListenAndServeTLS(opts.tlsCert, opts.tlsKey)
}
