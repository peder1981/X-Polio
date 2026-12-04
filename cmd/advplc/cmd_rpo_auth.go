package main

// cmd_rpo_auth.go — "advplc rpo auth <arquivo.aut>": lê e valida um arquivo
// de autorização de compilação do Protheus (.aut legado). Informativo: o
// advplc não aplica a autorização da Aquele-Que-Não-Deve-Ser-Nomeado (compila bytecode próprio), só
// reporta o que o arquivo diz e se está dentro da validade.
//
// KEY é credencial: por padrão sai mascarada. --settings imprime o bloco de
// settings do VS Code, que inclui a KEY real (é para isso que serve); o
// comando avisa que a saída contém um segredo.

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/advpl/compiler/pkg/rpo"
)

func cmdRpoAuth(args []string) error {
	var path string
	var asSettings bool
	for _, a := range args {
		switch a {
		case "--settings":
			asSettings = true
		default:
			if path == "" {
				path = a
			}
		}
	}
	if path == "" {
		return fmt.Errorf("uso: advplc rpo auth <arquivo.aut> [--settings]")
	}

	ak, err := rpo.ParseAuthFile(path)
	if err != nil {
		return err
	}

	if asSettings {
		// Saída pensada para colar no settings.json da extensão oficial.
		// Contém a KEY real — por isso o aviso vai para stderr, não para a
		// saída que o usuário copia.
		fmt.Fprintln(os.Stderr, "# ATENCAO: a saida abaixo contem a chave de compilacao (credencial). Nao commite nem cole em local publico.")
		b, _ := json.MarshalIndent(ak.VSCodeSettings(), "", "  ")
		fmt.Println(string(b))
		return nil
	}

	valErr := ak.Validate(time.Now())
	status := "OK (dentro da validade)"
	if valErr != nil {
		status = "INVALIDA: " + valErr.Error()
	}
	perm := "0 (nao pode sobrescrever fontes padrao Aquele-Que-Não-Deve-Ser-Nomeado)"
	if ak.CanOverwriteStandard() {
		perm = "1 (pode sobrescrever fontes padrao Aquele-Que-Não-Deve-Ser-Nomeado)"
	}
	fmt.Printf("Autorizacao de compilacao (.aut)\n")
	fmt.Printf("  ID         : %s\n", ak.ID)
	fmt.Printf("  Geracao    : %s\n", ak.Generation)
	fmt.Printf("  Validade   : %s\n", ak.Validation)
	fmt.Printf("  Permissao  : %s\n", perm)
	fmt.Printf("  Chave      : %s  (use --settings para o valor completo)\n", ak.MaskedKey())
	fmt.Printf("  Status     : %s\n", status)

	// expirada/malformada -> saída de erro, para encaixar em scripts.
	return valErr
}
