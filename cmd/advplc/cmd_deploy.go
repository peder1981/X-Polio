package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

// advplc deploy <fonte...> [--perfil xpolio-deploy.ini] [-I pasta]
//
// Valida os fontes com o check do X-Polio e, só se todos passarem, entrega a
// compilação a um compilador externo descrito no perfil (INI):
//
//	programa   = caminho do executável
//	argumentos = argumentos, separados por espaço
//	modelo     = (opcional) roteiro a gerar, relativo ao perfil
//
// Em argumentos e no modelo: {fontes} vira os caminhos absolutos separados
// por vírgula, {env:NOME} o valor da variável de ambiente (ausente = erro),
// e {roteiro} (só em argumentos) o arquivo temporário gerado do modelo, em
// CP1252, com permissão 0600, apagado no fim. O código de saída do
// compilador externo é o do advplc.
func cmdDeploy(args []string, stdout, stderr io.Writer) (int, error) {
	perfil := "xpolio-deploy.ini"
	var fontes, resto []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--perfil" && i+1 < len(args):
			perfil = args[i+1]
			i++
		case strings.HasPrefix(args[i], "-"):
			resto = append(resto, args[i:]...)
			i = len(args)
		default:
			fontes = append(fontes, args[i])
		}
	}
	if len(fontes) == 0 {
		return 1, errors.New("uso: advplc deploy <fonte...> [--perfil xpolio-deploy.ini] [-I pasta]")
	}
	cfg, err := lePerfilDeploy(perfil)
	if err != nil {
		return 1, err
	}
	if cfg["programa"] == "" {
		return 1, fmt.Errorf("%s: falta a chave programa", perfil)
	}

	opts := parseOptions(resto)
	abs := make([]string, len(fontes))
	falhou := false
	for i, f := range fontes {
		if abs[i], err = filepath.Abs(f); err != nil {
			return 1, err
		}
		avisos, err := checkFile(f, opts)
		mostraAvisos(f, avisos)
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", f, err)
			falhou = true
		}
	}
	if falhou {
		return 1, errors.New("check falhou: nada foi enviado ao compilador externo")
	}
	vars := map[string]string{"fontes": strings.Join(abs, ",")}

	if modelo := cfg["modelo"]; modelo != "" {
		if !filepath.IsAbs(modelo) {
			modelo = filepath.Join(filepath.Dir(perfil), modelo)
		}
		bruto, err := os.ReadFile(modelo)
		if err != nil {
			return 1, err
		}
		texto, err := expandeDeploy(string(bruto), vars)
		if err != nil {
			return 1, err
		}
		cp, err := charmap.Windows1252.NewEncoder().String(texto)
		if err != nil {
			return 1, fmt.Errorf("roteiro com caractere fora do CP1252: %w", err)
		}
		tmp, err := os.CreateTemp("", "xpolio-deploy-*.ini") // CreateTemp já cria com 0600
		if err != nil {
			return 1, err
		}
		defer os.Remove(tmp.Name())
		_, err = tmp.WriteString(cp)
		if cerr := tmp.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return 1, err
		}
		vars["roteiro"] = tmp.Name()
	}

	var argv []string
	for _, a := range strings.Fields(cfg["argumentos"]) {
		if a, err = expandeDeploy(a, vars); err != nil {
			return 1, err
		}
		argv = append(argv, a)
	}
	cmd := exec.Command(cfg["programa"], argv...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, stdout, stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}

// lePerfilDeploy lê chave = valor, ignorando seções e comentários (; ou #).
func lePerfilDeploy(caminho string) (map[string]string, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || l[0] == ';' || l[0] == '#' || l[0] == '[' {
			continue
		}
		if k, v, ok := strings.Cut(l, "="); ok {
			cfg[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}
	return cfg, sc.Err()
}

var reMarcaDeploy = regexp.MustCompile(`\{(env:[A-Za-z_][A-Za-z0-9_]*|fontes|roteiro)\}`)

func expandeDeploy(s string, vars map[string]string) (string, error) {
	var falta error
	out := reMarcaDeploy.ReplaceAllStringFunc(s, func(m string) string {
		nome := m[1 : len(m)-1]
		if env, ok := strings.CutPrefix(nome, "env:"); ok {
			v, ok := os.LookupEnv(env)
			if !ok && falta == nil {
				falta = fmt.Errorf("variável de ambiente %s não definida", env)
			}
			return v
		}
		v, ok := vars[nome]
		if !ok && falta == nil {
			falta = fmt.Errorf("{%s} sem valor (o perfil não tem modelo)", nome)
		}
		return v
	})
	return out, falta
}
