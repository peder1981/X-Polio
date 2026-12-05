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

// cmd_sign.go — "advplc sign" e "advplc verify": carimbo e verificação do
// trailer de assinatura PQ/T de artefatos (.bytecode). O formato binário
// mora em pkg/artifact; keystore resolve o signer; trust guarda as raízes.
//
// Exit codes de `advplc verify` (contrato para CI — não renumerar):
//
//	0  verificação OK — assinado válido, ou sem assinatura aceito por
//	   warn-allow (aviso no stderr, exit 0)
//	1  erro genérico: uso inválido, I/O, trust store/CRL ilegível,
//	   ErrMalformed, trust.ErrBadChain, trust.ErrInvalidCRL,
//	   trust.ErrCRLMissing
//	2  artefato adulterado (artifact.ErrTampered)
//	3  assinatura criptograficamente inválida (artifact.ErrBadSignature)
//	4  raiz fora do trust store / assinatura sem cadeia (trust.ErrUntrusted)
//	5  certificado revogado (trust.ErrRevoked)
//	6  certificado fora da janela de validade (trust.ErrExpired)
//	7  artefato sem assinatura rejeitado pela política (artifact.ErrUnsigned)
//	8  assinaturas insuficientes para min_signatures
//	   (artifact.ErrInsufficientSigs)
//	9  artefato cifrado sem decrypter configurado (artifact.ErrEncrypted)
//
// `advplc sign` e `advplc compile --sign` saem sempre 0/1 — falha de
// assinatura não tem semântica de diagnóstico tão rica quanto verify.

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/advpl/compiler/pkg/artifact"
	"github.com/advpl/compiler/pkg/keystore"
	"github.com/advpl/compiler/pkg/pqc"
	"github.com/advpl/compiler/pkg/trust"
	"github.com/advpl/compiler/pkg/ui"
)

// Exit codes de `advplc verify` — ver documentação no cabeçalho do arquivo.
const (
	exitVerifyOK           = 0
	exitVerifyGeral        = 1
	exitVerifyTampered     = 2
	exitVerifyBadSignature = 3
	exitVerifyUntrusted    = 4
	exitVerifyRevoked      = 5
	exitVerifyExpired      = 6
	exitVerifyUnsigned     = 7
	exitVerifyInsufficient = 8
	exitVerifyEncrypted    = 9
)

// Flags de sign/verify seguem o mesmo estilo de `advplc crypto`: --x v e
// --x=v para flags com valor, presença para booleanas.
var (
	signValueFlags = map[string]bool{
		"in": true, "key": true, "chain": true,
		"pass-env": true, "pass-file": true,
	}
	signBoolFlags = map[string]bool{"append": true, "require-sig": true}

	verifyValueFlags = map[string]bool{
		"in": true, "trust-store": true, "crl-dir": true,
	}
	verifyBoolFlags = map[string]bool{"quiet": true}
)

func printSignUsage() {
	fmt.Println(`uso: advplc sign --in app.bytecode --key URI [opções]

Assina um artefato (.bytecode) carimbando o trailer SIGBLOCK v1.

Opções:
  --in <path>          artefato a assinar (obrigatória; aceita posicional)
  --key <uri>          signer: file:path ou file:///abs/path
                       (file://host é rejeitado — não há transporte remoto)
  --chain <path>       JSON array de pqc.Certificate, folha→raiz (o emissor
                       inclui a cadeia que ancora no trust store do verificador)
  --append             adiciona a assinatura a artefato já assinado
                       (multi-sig); sem ela, re-assinatura é rejeitada
  --require-sig        marca o artefato como exigindo assinatura válida
                       na política do loader
  --pass-env <var>     passphrase da chave via variável de ambiente
  --pass-file <path>   passphrase da chave via arquivo
  Sem --pass-env/--pass-file e com stdin TTY, a passphrase é pedida
  sem eco. Key files v1 (legado) não usam passphrase.

Exemplos:
  advplc sign --in app.bytecode --key file:build.key.json --chain certs.json
  advplc sign app.bytecode --key file:///etc/xpolio/build.key.json --pass-env XPLIC_KEY_PASS`)
}

func printVerifyUsage() {
	fmt.Println(`uso: advplc verify --in app.bytecode [opções]

Verifica o trailer de assinatura de um artefato contra o trust store e as
CRLs, no instante atual.

Opções:
  --in <path>            artefato a verificar (obrigatória; aceita posicional)
  --trust-store <path>   trust store JSON
                         (default: ~/.config/xpolio/trust.json; arquivo
                         ausente usa a política padrão sem raízes)
  --crl-dir <dir>        diretório com CRLs *.json (opcional)
  --quiet                não lista os signatários

Exit codes: 0 ok | 1 genérico | 2 adulterado | 3 assinatura inválida |
4 untrusted | 5 revogado | 6 expirado | 7 sem assinatura (policy) |
8 assinaturas insuficientes | 9 cifrado

Exemplos:
  advplc verify app.bytecode
  advplc verify --in app.bytecode --trust-store prod.json --crl-dir crl.d`)
}

func cmdSign(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printSignUsage()
		return nil
	}
	f, err := parseFlagArgs(args, signValueFlags, signBoolFlags)
	if err != nil {
		return err
	}
	in := f.values["in"]
	if in == "" && len(f.positionals) > 0 {
		in = f.positionals[0]
	}
	if in == "" {
		return errors.New("flag obrigatória ausente: --in")
	}
	if f.values["key"] == "" {
		return errors.New("flag obrigatória ausente: --key")
	}
	popts, err := resolveKeyPassphrase(f.values["pass-env"], f.values["pass-file"])
	if err != nil {
		return err
	}
	return assinaArtefatoCLI(in, f.values["key"], f.values["chain"], popts,
		artifact.SignOptions{
			Append:     f.values["append"] != "",
			RequireSig: f.values["require-sig"] != "",
		})
}

func cmdVerify(args []string) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printVerifyUsage()
		return exitVerifyOK
	}
	f, err := parseFlagArgs(args, verifyValueFlags, verifyBoolFlags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "verify: %v\n", err)
		return exitVerifyGeral
	}
	in := f.values["in"]
	if in == "" && len(f.positionals) > 0 {
		in = f.positionals[0]
	}
	if in == "" {
		fmt.Fprintln(os.Stderr, "verify: flag obrigatória ausente: --in")
		return exitVerifyGeral
	}
	quiet := f.values["quiet"] != ""

	store, err := carregaTrustStoreCLI(f.values["trust-store"], !quiet)
	if err != nil {
		fmt.Fprintf(os.Stderr, "verify: %v\n", err)
		return exitVerifyGeral
	}
	var crls []*trust.CRL
	if f.values["crl-dir"] != "" {
		crls, err = trust.LoadCRLDir(f.values["crl-dir"])
		if err != nil {
			fmt.Fprintf(os.Stderr, "verify: %v\n", err)
			return exitVerifyGeral
		}
	}

	res, _, err := artifact.Verify(in, store, crls, time.Now())
	if err != nil {
		fmt.Fprintf(os.Stderr, "verify: %v\n", err)
		return verifyExitCode(err)
	}
	if res.Unsigned {
		fmt.Fprintf(os.Stderr, "unsigned: artefato sem assinatura (warn-allow): %s\n", in)
		return exitVerifyOK
	}
	if !quiet {
		for i, s := range res.Signers {
			fmt.Printf("signer[%d]: alg=%s fp=%s subject=%s\n",
				i, s.Algorithm, fpCurto(s.Fingerprint), s.Subject)
		}
		n := len(res.Signers)
		plural := "assinaturas"
		if n == 1 {
			plural = "assinatura"
		}
		fmt.Printf("verificação OK (%d %s)\n", n, plural)
	}
	return exitVerifyOK
}

// verifyExitCode classifica o erro de artifact.Verify e
// artifact.VerifyManifest nos códigos documentados no cabeçalho do
// arquivo — ErrManifestMismatch (arquivo diverge/ausente do manifesto de
// release) mapeia para o mesmo 2 de ErrTampered: ambos são "conteúdo
// diverge do declarado". Erros sem sentinela própria — ErrMalformed,
// ErrBadChain, ErrInvalidCRL, ErrCRLMissing, I/O — caem no genérico 1.
func verifyExitCode(err error) int {
	switch {
	case errors.Is(err, artifact.ErrTampered), errors.Is(err, artifact.ErrManifestMismatch):
		return exitVerifyTampered
	case errors.Is(err, artifact.ErrBadSignature):
		return exitVerifyBadSignature
	case errors.Is(err, trust.ErrUntrusted):
		return exitVerifyUntrusted
	case errors.Is(err, trust.ErrRevoked):
		return exitVerifyRevoked
	case errors.Is(err, trust.ErrExpired):
		return exitVerifyExpired
	case errors.Is(err, artifact.ErrUnsigned):
		return exitVerifyUnsigned
	case errors.Is(err, artifact.ErrInsufficientSigs):
		return exitVerifyInsufficient
	case errors.Is(err, artifact.ErrEncrypted):
		return exitVerifyEncrypted
	default:
		return exitVerifyGeral
	}
}

// assinaArtefatoCLI é o fluxo único de assinatura de `advplc sign` e de
// `advplc compile --sign`: resolve signer+cadeia e carimba o trailer.
func assinaArtefatoCLI(path, keyURI, chainPath string, popts *keystore.OpenOptions, so artifact.SignOptions) error {
	signer, chain, err := resolveAssinaturaCLI(keyURI, chainPath, popts)
	if err != nil {
		return err
	}
	return carimbaArtefato(path, signer, chain, so)
}

// resolveAssinaturaCLI é a parte "falha cedo" do fluxo de assinatura:
// abre o signer (com prompt TTY quando necessário), carrega a cadeia e
// confere que a folha corresponde à chave. compile --sign a chama ANTES
// de compilar/gravar para não deixar .bytecode não-assinado no disco.
func resolveAssinaturaCLI(keyURI, chainPath string, popts *keystore.OpenOptions) (keystore.Signer, []*pqc.Certificate, error) {
	signer, err := abreSignerCLI(keyURI, popts)
	if err != nil {
		return nil, nil, err
	}
	chain, err := loadChainFile(chainPath)
	if err != nil {
		return nil, nil, err
	}
	if err := confereFolhaSigner(signer, chain); err != nil {
		return nil, nil, err
	}
	return signer, chain, nil
}

// resolveSignOpts resolve signer e cadeia a partir de Options — nil,nil
// quando opts.sign está desligado. compile --sign a usa antes de
// compilar para falhar cedo (chave/URI/cadeia/passphrase erradas não
// geram .bytecode não-assinado).
func resolveSignOpts(opts *Options) (keystore.Signer, []*pqc.Certificate, error) {
	if !opts.sign {
		return nil, nil, nil
	}
	if opts.signKey == "" {
		return nil, nil, errors.New("--sign exige --key <uri> (ex.: file:build.key.json)")
	}
	popts, err := resolveKeyPassphrase(opts.passEnv, opts.passFile)
	if err != nil {
		return nil, nil, err
	}
	return resolveAssinaturaCLI(opts.signKey, opts.signChain, popts)
}

// carimbaArtefato assina o artefato já gravado em path e imprime o
// resumo — a parte do fluxo que exige o arquivo existente.
func carimbaArtefato(path string, signer keystore.Signer, chain []*pqc.Certificate, so artifact.SignOptions) error {
	if err := artifact.Sign(path, signer, chain, so); err != nil {
		return err
	}
	payload, _, err := artifact.ExtractPayload(path)
	if err != nil {
		return err
	}
	digest := artifact.Digest(payload)
	fmt.Printf("assinado: %s (alg=%s, digest=sha3-256:%s…)\n",
		path, signer.Algorithm(), hex.EncodeToString(digest[:8]))
	return nil
}

// resolveKeyPassphrase monta o keystore.OpenOptions a partir de --pass-env
// e --pass-file (mutuamente exclusivos). Sem nenhum dos dois, popts sai sem
// passphrase e abreSignerCLI decide se vale prompt TTY no retry.
// Compartilhado com a Task 13 (cert issue, crl issue, key-migrate).
func resolveKeyPassphrase(passEnv, passFile string) (*keystore.OpenOptions, error) {
	if passEnv != "" && passFile != "" {
		return nil, errors.New("--pass-env e --pass-file são mutuamente exclusivos")
	}
	opts := &keystore.OpenOptions{PassEnv: passEnv}
	if passFile != "" {
		b, err := os.ReadFile(passFile)
		if err != nil {
			return nil, fmt.Errorf("ler --pass-file %s: %w", passFile, err)
		}
		opts.Passphrase = []byte(strings.TrimRight(string(b), "\r\n"))
		if len(opts.Passphrase) == 0 {
			return nil, fmt.Errorf("--pass-file %s vazio", passFile)
		}
	}
	return opts, nil
}

// abreSignerCLI abre o signer da URI. Se a chave exige passphrase (key
// file v2) e nenhuma foi resolvida, pede sem eco quando stdin é TTY e
// tenta de novo; sem TTY propaga keystore.ErrNoPassphrase. Key files v1
// abrem sem passphrase direto.
func abreSignerCLI(uri string, popts *keystore.OpenOptions) (keystore.Signer, error) {
	signer, err := keystore.OpenSigner(uri, popts)
	if err == nil || !errors.Is(err, keystore.ErrNoPassphrase) {
		return signer, err
	}
	if !ui.IsTerminal(os.Stdin) {
		return nil, err
	}
	fmt.Fprint(os.Stderr, "Passphrase da chave: ")
	b, rerr := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if rerr != nil {
		return nil, fmt.Errorf("lendo passphrase: %w", rerr)
	}
	return keystore.OpenSigner(uri, &keystore.OpenOptions{Passphrase: b})
}

// loadChainFile lê o --chain: JSON array de pqc.Certificate (folha→raiz).
// Caminho vazio devolve nil — assinatura sem cadeia é permitida por Sign
// e rejeitada por Verify (assinatura sem cadeia não ancora em trust store).
// Decode é estrito (campos desconhecidos = erro), mesma postura do parser
// de trailer e do trust store.
func loadChainFile(path string) ([]*pqc.Certificate, error) {
	if path == "" {
		return nil, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("ler --chain %s: %w", path, err)
	}
	var chain []*pqc.Certificate
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&chain); err != nil {
		return nil, fmt.Errorf("--chain %s inválido: %w", path, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("--chain %s inválido: dados após o array JSON", path)
	}
	return chain, nil
}

// confereFolhaSigner rejeita cadeia cuja folha não corresponde à chave do
// signer — o erro mais comum de operação é embutir a cadeia de outro
// certificado, e o trailer gravado não verificaria nunca (a assinatura é
// conferida contra subject_public_key da folha).
func confereFolhaSigner(signer keystore.Signer, chain []*pqc.Certificate) error {
	if len(chain) == 0 {
		return nil
	}
	leaf := chain[0]
	if leaf == nil {
		return errors.New("--chain: folha (chain[0]) ausente")
	}
	if leaf.SubjectAlgorithm != signer.Algorithm() {
		return fmt.Errorf("--chain: subject_algorithm da folha %q difere do signer %q",
			leaf.SubjectAlgorithm, signer.Algorithm())
	}
	pk, err := base64.StdEncoding.DecodeString(leaf.SubjectPublicKey)
	if err != nil {
		return fmt.Errorf("--chain: subject_public_key da folha ilegível: %w", err)
	}
	if !bytes.Equal(pk, signer.Public()) {
		return errors.New("--chain: folha não corresponde à chave pública do signer")
	}
	return nil
}

// carregaTrustStoreCLI resolve --trust-store (ou o default) e carrega.
// Arquivo ausente cai no DefaultStore via LoadStore; warnMissing controla
// o aviso "store ausente → política padrão": verify avisa sempre (raízes
// vazias derrubam qualquer artefato assinado, e o silêncio esconderia um
// typo de caminho); exec só avisa com caminho explícito — o default
// ausente é o caso comum do artefato legado.
func carregaTrustStoreCLI(path string, warnMissing bool) (*trust.Store, error) {
	if path == "" {
		path = defaultTrustStorePath()
	}
	if warnMissing {
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "aviso: trust store %s ausente — política padrão, sem raízes confiáveis\n", path)
		}
	}
	return trust.LoadStore(path)
}

// defaultTrustStorePath é o trust store padrão do operador:
// $XDG_CONFIG_HOME/xpolio/trust.json (os.UserConfigDir), com fallback
// para ~/.config quando a var/lookup falha.
func defaultTrustStorePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		if home, herr := os.UserHomeDir(); herr == nil {
			dir = filepath.Join(home, ".config")
		}
	}
	return filepath.Join(dir, "xpolio", "trust.json")
}

// verificaArtefatoExec é o hook de política do loader (`advplc exec`):
// artifact.Verify é fail-closed quando o artefato tem trailer e aplica a
// política unsigned do trust store quando não tem — o default é warn-allow
// (--allow-unsigned já vem ligado; só --trust-store com policy "deny"
// fecha a porta). Devolve o payload puro para LoadBytecodeBytes: o
// trailer binário corromperia o json.Unmarshal do .bytecode.
//
// NOTA: `advplc run` compila o fonte em memória e não passa por arquivo,
// logo a política de artefato não se aplica — por isso o hook fica só no
// exec, que é o único ponto de carga de .bytecode do runtime.
func verificaArtefatoExec(path string, opts *Options) ([]byte, error) {
	store, err := carregaTrustStoreCLI(opts.trustStore, opts.trustStore != "")
	if err != nil {
		return nil, err
	}
	var crls []*trust.CRL
	if opts.crlDir != "" {
		crls, err = trust.LoadCRLDir(opts.crlDir)
		if err != nil {
			return nil, err
		}
	}
	// --allow-unsigned: escape hatch explícito para rodar artefato legado
	// mesmo quando a política do trust store é "deny". Sem a flag, a
	// política do store decide (warn-allow no DefaultStore).
	if opts.allowUnsigned && store.Policy.Unsigned == trust.UnsignedDeny {
		store.Policy.Unsigned = trust.UnsignedWarnAllow
	}
	res, payload, err := artifact.Verify(path, store, crls, time.Now())
	if err != nil {
		// Artefato cifrado: as assinaturas já verificaram (o erro só sai
		// depois de autenticar) — falta o decrypter de --decrypt-key.
		if errors.Is(err, artifact.ErrEncrypted) {
			return decifraArtefatoExec(path, opts)
		}
		return nil, fmt.Errorf("verificação do artefato %s: %w", path, err)
	}
	if res.Unsigned {
		fmt.Fprintf(os.Stderr, "aviso: artefato sem assinatura (legado v0): %s\n", path)
	}
	return payload, nil
}

// fpCurto abrevia um fingerprint canônico para o log de verify:
// "sha3-256:" + 8 bytes iniciais em hex + reticência — formato da saída
// de auditoria definido na spec.
func fpCurto(fp string) string {
	const max = len("sha3-256:") + 16
	if len(fp) <= max {
		return fp
	}
	return fp[:max] + "…"
}
