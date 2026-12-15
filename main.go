package main

// main.go — CLI do ARA 804 Design de Marcas.
// Identidade visual completa a partir de uma ideia, 100% local:
// monograma geométrico, paleta por harmonia com contraste WCAG,
// escala tipográfica, nomes/slogans e folha de marca em SVG.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 804 — Design de Marcas
Da ideia ao letreiro, sem sair da mesa de prova.

Uso:
  ara804 demo                       prova com a marca fictícia Café Aurora
  ara804 marca "Nome" --cor #hex    identidade completa (JSON no terminal)
         [--harmonia analoga|complementar|triadica] [--folha folha.svg]
  ara804 paleta #hex [harmonia]     paleta por harmonia + contraste WCAG
  ara804 nomes [semente] [quantos]  nomes e slogans por morfemas
  ara804 serve [porta]              mesa de prova web em http://127.0.0.1:8040
  ara804 grafico [arquivo]          leque da paleta da demo em SVG
                                    (padrão: assets/grafico.svg)
  ara804 versao                     mostra a versão
  ara804 help                       esta ajuda

Exemplo:  ./bin/ara804 marca "Café Aurora" --cor #C7512C --folha folha.svg
Tudo local e determinístico: mesmo nome + mesma cor = mesma identidade.
`

func opcao(args []string, nome string) (string, bool) {
	for i, a := range args {
		if a == nome && i+1 < len(args) {
			return args[i+1], true
		}
		if strings.HasPrefix(a, nome+"=") {
			return strings.TrimPrefix(a, nome+"="), true
		}
	}
	return "", false
}

func imprimirJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	erro := func(err error, codigo int) {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(codigo)
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 804 Design de Marcas %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			erro(err, 1)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "marca":
		if len(args) < 2 {
			erro(fmt.Errorf("uso: ara804 marca \"Nome da marca\" --cor #RRGGBB"), 2)
		}
		corTxt, _ := opcao(args, "--cor")
		if corTxt == "" {
			corTxt = demoCor
		}
		base, err := ParseHex(corTxt)
		if err != nil {
			erro(err, 2)
		}
		harmonia, _ := opcao(args, "--harmonia")
		id, err := GerarIdentidade(args[1], base, harmonia)
		if err != nil {
			erro(err, 2)
		}
		if folha, ok := opcao(args, "--folha"); ok {
			if err := os.WriteFile(folha, []byte(id.Folha), 0o644); err != nil {
				erro(err, 1)
			}
			fmt.Fprintf(os.Stderr, "folha de marca gravada em %s\n", folha)
		}
		imprimirJSON(id)
	case "paleta":
		if len(args) < 2 {
			erro(fmt.Errorf("uso: ara804 paleta #RRGGBB [analoga|complementar|triadica]"), 2)
		}
		base, err := ParseHex(args[1])
		if err != nil {
			erro(err, 2)
		}
		harmonia := "analoga"
		if len(args) > 2 {
			harmonia = args[2]
		}
		paleta, err := Paleta(base, harmonia)
		if err != nil {
			erro(err, 2)
		}
		imprimirJSON(map[string]any{
			"cor_base": base.Hex(), "nome_da_cor": NomeCor(base),
			"harmonia": harmonia, "paleta": paleta,
		})
	case "nomes":
		semente := uint32(804)
		quantos := 8
		if len(args) > 1 {
			n, err := strconv.ParseUint(args[1], 10, 32)
			if err != nil {
				erro(fmt.Errorf("semente inválida: %s", args[1]), 2)
			}
			semente = uint32(n)
		}
		if len(args) > 2 {
			n, err := strconv.Atoi(args[2])
			if err != nil {
				erro(fmt.Errorf("quantidade inválida: %s", args[2]), 2)
			}
			quantos = n
		}
		for _, s := range SugerirNomes(semente, quantos) {
			fmt.Printf("%-24s %s\n", s.Nome, s.Slogan)
		}
	case "serve", "servir":
		porta := 8040
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				erro(fmt.Errorf("porta inválida: %s", args[1]), 2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			erro(err, 1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		io.WriteString(os.Stderr, ajuda)
		os.Exit(2)
	}
}
