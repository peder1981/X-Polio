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

// cmd_release.go — "advplc release": manifesto de release assinável
// (MANIFEST.xpsig.json). Subcomandos:
//
//	release manifest  gera o manifesto de um diretório (hash SHA3-256 +
//	                  tamanho por arquivo, paths relativos ordenados)
//	release sign      assina o manifesto (append — multi-sig natural)
//	release verify    re-hasheia o diretório contra o manifesto e
//	                  verifica assinaturas/cadeia contra o trust store
//
// Exit codes: `release manifest` e `release sign` saem 0/1 (erro genérico
// no stderr); `release verify` segue o contrato de `advplc verify` —
// ErrManifestMismatch (arquivo adulterado/ausente) mapeia para 2, o mesmo
// código de ErrTampered (ambos são "conteúdo diverge do declarado").
// Arquivo EXTRA no diretório é não-fatal: avisado no stderr, exit 0.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/advpl/compiler/pkg/artifact"
	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
)

// Flags de release seguem o mesmo estilo de sign/verify/crypto: --x v e
// --x=v para flags com valor, presença para booleanas.
var (
	releaseManifestValueFlags = map[string]bool{
		"dir": true, "release-id": true, "out": true, "exclude": true,
	}
	releaseSignValueFlags = map[string]bool{
		"in": true, "key": true, "chain": true,
		"pass-env": true, "pass-file": true,
	}
	releaseVerifyValueFlags = map[string]bool{
		"manifest": true, "dir": true,
		"trust-store": true, "crl-dir": true,
	}
	releaseVerifyBoolFlags = map[string]bool{"quiet": true}
)

// releaseManifestName é o nome canônico gravado quando --out não é dado.
const releaseManifestName = "MANIFEST.xpsig.json"

func printReleaseUsage() {
	fmt.Print(releaseUsage)
}

// releaseUsage é o texto de ajuda dos subcomandos release — impresso em
// stdout via `release --help` e em stderr após erro de uso (subcomando
// desconhecido), como manda a convenção de CLI.
const releaseUsage = `uso: advplc release <subcomando>

Manifesto de release assinável: cobre todos os arquivos de um diretório
por SHA3-256+tamanho, com assinaturas acumuláveis (multi-sig) verificadas
contra o trust store.

Subcomandos:
  manifest --dir dist/ --release-id v1.2.3 [--out MANIFEST.xpsig.json]
           [--exclude "*.sig,*.tmp"]
       gera o manifesto do diretório (paths relativos, ordem
       lexicográfica; o próprio manifesto e os patterns são excluídos).
       --out default: <dir>/MANIFEST.xpsig.json
  sign --in MANIFEST.xpsig.json --key file:k.json [--chain certs.json]
       [--pass-env V|--pass-file F]
       adiciona uma assinatura ao manifesto (multi-sig natural — cada
       sign adiciona uma ManifestSig)
  verify --manifest M --dir dist/ [--trust-store p] [--crl-dir d]
         [--quiet]
       re-hasheia o diretório contra o manifesto e verifica assinaturas,
       cadeia e revogação no instante atual.
       --quiet não lista signatários nem imprime o resumo final

Exit codes de "release verify" (mesmo contrato de "advplc verify"):
  0 ok | 1 genérico | 2 arquivo diverge/ausente | 3 assinatura inválida |
  4 untrusted | 5 revogado | 6 expirado | 7 sem assinatura (policy) |
  8 assinaturas insuficientes

Exemplos:
  advplc release manifest --dir dist/ --release-id v1.2.3 --exclude "*.sig"
  advplc release sign --in dist/MANIFEST.xpsig.json --key file:release.key.json --chain certs.json
  advplc release verify --manifest dist/MANIFEST.xpsig.json --dir dist/ --trust-store prod.json
`

// cmdRelease despacha os subcomandos. Devolve exit code (não error):
// "release verify" tem contrato de códigos próprio e os demais saem 0/1.
func cmdRelease(args []string) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printReleaseUsage()
		return 0
	}
	switch args[0] {
	case "manifest":
		return cmdReleaseManifest(args[1:])
	case "sign":
		return cmdReleaseSign(args[1:])
	case "verify":
		return cmdReleaseVerify(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "release: subcomando desconhecido: %s\n\n", args[0])
		fmt.Fprint(os.Stderr, releaseUsage)
		return exitVerifyGeral
	}
}

func cmdReleaseManifest(args []string) int {
	f, err := parseFlagArgs(args, releaseManifestValueFlags, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release manifest: %v\n", err)
		return exitVerifyGeral
	}
	dir := f.values["dir"]
	if dir == "" && len(f.positionals) > 0 {
		dir = f.positionals[0]
	}
	if dir == "" {
		fmt.Fprintln(os.Stderr, "release manifest: flag obrigatória ausente: --dir")
		return exitVerifyGeral
	}
	if f.values["release-id"] == "" {
		fmt.Fprintln(os.Stderr, "release manifest: flag obrigatória ausente: --release-id")
		return exitVerifyGeral
	}
	out := f.values["out"]
	if out == "" {
		out = filepath.Join(dir, releaseManifestName)
	}
	exclude := splitCommaList(f.values["exclude"])

	m, err := artifact.BuildManifest(dir, f.values["release-id"], exclude)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release manifest: %v\n", err)
		return exitVerifyGeral
	}
	if err := artifact.SaveManifest(out, m); err != nil {
		fmt.Fprintf(os.Stderr, "release manifest: %v\n", err)
		return exitVerifyGeral
	}
	fmt.Printf("manifesto gravado: %s (release %s, %d arquivo(s))\n", out, m.ReleaseID, len(m.Files))
	return 0
}

func cmdReleaseSign(args []string) int {
	f, err := parseFlagArgs(args, releaseSignValueFlags, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release sign: %v\n", err)
		return exitVerifyGeral
	}
	in := f.values["in"]
	if in == "" && len(f.positionals) > 0 {
		in = f.positionals[0]
	}
	if in == "" {
		fmt.Fprintln(os.Stderr, "release sign: flag obrigatória ausente: --in")
		return exitVerifyGeral
	}
	if f.values["key"] == "" {
		fmt.Fprintln(os.Stderr, "release sign: flag obrigatória ausente: --key")
		return exitVerifyGeral
	}
	popts, err := resolveKeyPassphrase(f.values["pass-env"], f.values["pass-file"])
	if err != nil {
		fmt.Fprintf(os.Stderr, "release sign: %v\n", err)
		return exitVerifyGeral
	}
	// Mesma resolução de `advplc sign`: signer + cadeia com folha
	// conferida contra a chave — falha cedo, antes de tocar o manifesto.
	signer, chain, err := resolveAssinaturaCLI(f.values["key"], f.values["chain"], popts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release sign: %v\n", err)
		return exitVerifyGeral
	}
	m, err := artifact.LoadManifest(in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release sign: %v\n", err)
		return exitVerifyGeral
	}
	if err := artifact.SignManifest(m, signer, chain); err != nil {
		fmt.Fprintf(os.Stderr, "release sign: %v\n", err)
		return exitVerifyGeral
	}
	if err := artifact.SaveManifest(in, m); err != nil {
		fmt.Fprintf(os.Stderr, "release sign: %v\n", err)
		return exitVerifyGeral
	}
	fp := pqc.PublicKeyFingerprint(signer.Algorithm(), signer.Public())
	fmt.Printf("manifesto assinado: %s (alg=%s, fp=%s, %d assinatura(s))\n",
		in, signer.Algorithm(), fpCurto(fp), len(m.Signatures))
	return 0
}

func cmdReleaseVerify(args []string) int {
	f, err := parseFlagArgs(args, releaseVerifyValueFlags, releaseVerifyBoolFlags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release verify: %v\n", err)
		return exitVerifyGeral
	}
	manifestPath := f.values["manifest"]
	if manifestPath == "" && len(f.positionals) > 0 {
		manifestPath = f.positionals[0]
	}
	if manifestPath == "" {
		fmt.Fprintln(os.Stderr, "release verify: flag obrigatória ausente: --manifest")
		return exitVerifyGeral
	}
	dir := f.values["dir"]
	if dir == "" {
		// Sem --dir explícito, o diretório do manifesto é o alvo natural:
		// MANIFEST.xpsig.json mora na raiz do release.
		dir = filepath.Dir(manifestPath)
	}
	quiet := f.values["quiet"] != ""

	m, err := artifact.LoadManifest(manifestPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release verify: %v\n", err)
		return exitVerifyGeral
	}
	store, err := carregaTrustStoreCLI(f.values["trust-store"], !quiet)
	if err != nil {
		fmt.Fprintf(os.Stderr, "release verify: %v\n", err)
		return exitVerifyGeral
	}
	var crls []*trust.CRL
	if f.values["crl-dir"] != "" {
		crls, err = trust.LoadCRLDir(f.values["crl-dir"])
		if err != nil {
			fmt.Fprintf(os.Stderr, "release verify: %v\n", err)
			return exitVerifyGeral
		}
	}

	res, err := artifact.VerifyManifest(m, dir, store, crls, time.Now())
	if err != nil {
		fmt.Fprintf(os.Stderr, "release verify: %v\n", err)
		return verifyExitCode(err)
	}
	if res.Unsigned {
		fmt.Fprintf(os.Stderr, "unsigned: manifesto sem assinatura (warn-allow): %s\n", manifestPath)
	}
	for _, extra := range res.Extras {
		fmt.Fprintf(os.Stderr, "aviso: arquivo extra não listado no manifesto: %s\n", extra)
	}
	if !quiet {
		for i, s := range res.Signers {
			fmt.Printf("signer[%d]: alg=%s fp=%s subject=%s\n",
				i, s.Algorithm, fpCurto(s.Fingerprint), s.Subject)
		}
		fmt.Printf("verificação OK (release %s, %d arquivo(s), %d assinatura(s))\n",
			m.ReleaseID, len(m.Files), len(res.Signers))
	}
	return exitVerifyOK
}

// splitCommaList divide uma flag de lista por vírgula ("*.sig,*.tmp")
// em itens aparados — nil em, lista limpa out.
func splitCommaList(s string) []string {
	var out []string
	for _, item := range strings.Split(s, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}
