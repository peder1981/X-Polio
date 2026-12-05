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

package main

// cmd_rpo_token.go — "advplc rpo token": emite e verifica JWT próprio do
// X-Polio/AdvPP a partir de uma autorização `.aut` legada.
//
// Limite explícito: este não é o compileToken da Aquele-Que-Não-Deve-Ser-Nomeado e nenhum AppServer o
// aceita. Ele existe para tooling/automação do próprio X-Polio, assinado com
// um segredo do operador.

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/advpl/compiler/pkg/rpo"
)

const (
	defaultTokenSecretEnv = "ADVPP_TOKEN_SECRET"
	defaultTokenIssuer    = "xpolio-advpp"
	defaultTokenAudience  = "xpolio-tooling"
)

type tokenFlags struct {
	secret      string
	secretEnv   string
	ttl         time.Duration
	issuer      string
	audience    string
	out         string
	file        string
	positionals []string
}

func tokenFlagValue(args []string, i *int, arg, name string) (string, bool, error) {
	if strings.HasPrefix(arg, "--"+name+"=") {
		return strings.TrimPrefix(arg, "--"+name+"="), true, nil
	}
	if arg == "--"+name {
		if *i+1 >= len(args) {
			return "", true, fmt.Errorf("flag --%s sem valor", name)
		}
		*i++
		return args[*i], true, nil
	}
	return "", false, nil
}

func parseTokenFlags(args []string) (*tokenFlags, error) {
	f := &tokenFlags{
		secretEnv: defaultTokenSecretEnv,
		ttl:       time.Hour,
		issuer:    defaultTokenIssuer,
		audience:  defaultTokenAudience,
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		matched := false
		for _, spec := range []struct {
			name string
			set  func(string)
		}{
			{"secret", func(v string) { f.secret = v }},
			{"secret-env", func(v string) { f.secretEnv = v }},
			{"issuer", func(v string) { f.issuer = v }},
			{"audience", func(v string) { f.audience = v }},
			{"out", func(v string) { f.out = v }},
			{"file", func(v string) { f.file = v }},
		} {
			v, ok, err := tokenFlagValue(args, &i, a, spec.name)
			if err != nil {
				return nil, err
			}
			if ok {
				spec.set(v)
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		if v, ok, err := tokenFlagValue(args, &i, a, "ttl"); err != nil {
			return nil, err
		} else if ok {
			ttl, err := time.ParseDuration(v)
			if err != nil {
				return nil, fmt.Errorf("--ttl inválido (%q): %w", v, err)
			}
			f.ttl = ttl
			continue
		}
		if strings.HasPrefix(a, "--") {
			return nil, fmt.Errorf("flag desconhecida: %s", a)
		}
		f.positionals = append(f.positionals, a)
	}
	return f, nil
}

func resolveTokenSecret(f *tokenFlags) (string, error) {
	if f.secret != "" {
		return f.secret, nil
	}
	name := f.secretEnv
	if name == "" {
		name = defaultTokenSecretEnv
	}
	if v := os.Getenv(name); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("segredo de assinatura ausente: use --secret ou defina %s", name)
}

func cmdRpoToken(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf(`uso: advplc rpo token <subcomando>

Subcomandos:
  mint <arquivo.aut> [--ttl 1h] [--issuer xpolio-advpp] [--audience xpolio-tooling]
       [--out token.jwt] [--secret segredo|--secret-env ADVPP_TOKEN_SECRET]
                                            emite JWT próprio do X-Polio a partir do .aut
  verify <token|--file token.jwt> [--secret segredo|--secret-env ADVPP_TOKEN_SECRET]
       [--issuer xpolio-advpp] [--audience xpolio-tooling]
                                            verifica assinatura, validade, issuer/audience e claims do JWT X-Polio

ATENÇÃO: este JWT é do X-Polio/AdvPP, não é o compileToken da Aquele-Que-Não-Deve-Ser-Nomeado e nenhum
AppServer da Aquele-Que-Não-Deve-Ser-Nomeado o aceita.`)
	}

	switch args[0] {
	case "mint":
		return cmdRpoTokenMint(args[1:])
	case "verify":
		return cmdRpoTokenVerify(args[1:])
	default:
		return fmt.Errorf("subcomando de token desconhecido: %s", args[0])
	}
}

func cmdRpoTokenMint(args []string) error {
	f, err := parseTokenFlags(args)
	if err != nil {
		return err
	}
	if len(f.positionals) != 1 {
		return fmt.Errorf("uso: advplc rpo token mint <arquivo.aut> [--ttl 1h] [--out token.jwt]")
	}
	secret, err := resolveTokenSecret(f)
	if err != nil {
		return err
	}
	ak, err := rpo.ParseAuthFile(f.positionals[0])
	if err != nil {
		return err
	}
	token, err := rpo.MintAuthToken(ak, secret, time.Now(), f.ttl, f.issuer, f.audience)
	if err != nil {
		return err
	}

	if f.out != "" {
		out, err := os.OpenFile(f.out, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		if _, err := out.WriteString(token + "\n"); err != nil {
			out.Close()
			return err
		}
		if err := out.Chmod(0o600); err != nil {
			out.Close()
			return err
		}
		if err := out.Close(); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "Token X-Polio gravado em %s (nao eh compileToken Aquele-Que-Não-Deve-Ser-Nomeado).\n", f.out)
		return nil
	}
	fmt.Fprintln(os.Stderr, "# ATENCAO: token X-Polio/AdvPP; nao eh compileToken Aquele-Que-Não-Deve-Ser-Nomeado.")
	fmt.Println(token)
	return nil
}

func cmdRpoTokenVerify(args []string) error {
	f, err := parseTokenFlags(args)
	if err != nil {
		return err
	}
	if len(f.positionals) > 1 || (len(f.positionals) == 1 && f.file != "") {
		return fmt.Errorf("uso: advplc rpo token verify <token|--file token.jwt> [--secret segredo] [--issuer xpolio-advpp] [--audience xpolio-tooling]")
	}
	if len(f.positionals) == 0 && f.file == "" {
		return fmt.Errorf("uso: advplc rpo token verify <token|--file token.jwt> [--secret segredo] [--issuer xpolio-advpp] [--audience xpolio-tooling]")
	}
	secret, err := resolveTokenSecret(f)
	if err != nil {
		return err
	}
	token := ""
	if f.file != "" {
		b, err := os.ReadFile(f.file)
		if err != nil {
			return err
		}
		token = strings.TrimSpace(string(b))
	} else {
		token = f.positionals[0]
	}
	claims, err := rpo.VerifyAuthToken(token, secret, time.Now())
	if err != nil {
		return err
	}
	if claims.Issuer != f.issuer {
		return fmt.Errorf("issuer inesperado: %q (esperado %q)", claims.Issuer, f.issuer)
	}
	if claims.Audience != f.audience {
		return fmt.Errorf("audience inesperado: %q (esperado %q)", claims.Audience, f.audience)
	}
	perm := "0 (nao pode sobrescrever fontes padrao Aquele-Que-Não-Deve-Ser-Nomeado)"
	if claims.XPolio.OverwriteStandard {
		perm = "1 (pode sobrescrever fontes padrao Aquele-Que-Não-Deve-Ser-Nomeado)"
	}
	fmt.Printf("Token X-Polio valido (nao eh compileToken Aquele-Que-Não-Deve-Ser-Nomeado)\n")
	fmt.Printf("  Issuer     : %s\n", claims.Issuer)
	fmt.Printf("  Audience   : %s\n", claims.Audience)
	fmt.Printf("  ID .aut    : %s\n", claims.XPolio.AuthID)
	fmt.Printf("  Permissao  : %s\n", perm)
	fmt.Printf("  Emitido em : %s\n", time.Unix(claims.IssuedAt, 0).UTC().Format(time.RFC3339))
	fmt.Printf("  Expira em  : %s\n", time.Unix(claims.ExpiresAt, 0).UTC().Format(time.RFC3339))
	fmt.Printf("  KEY SHA256 : %s\n", claims.XPolio.KeySHA256)
	return nil
}
