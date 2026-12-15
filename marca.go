package main

// marca.go — o núcleo do ateliê: monograma geométrico a partir do nome
// (iniciais + formas combináveis sobre grade de construção), escala
// tipográfica modular, nomes/slogans por morfemas com semente e a
// folha de marca (brand sheet) em SVG exportável. Tudo determinístico:
// o mesmo nome + a mesma cor geram byte a byte a mesma identidade.

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// Iniciais extrai até duas iniciais do nome, pulando conectivos
// ("de", "da", "do", "e", "&"). "Café Aurora" → "CA".
func Iniciais(nome string) string {
	conectivos := map[string]bool{"de": true, "da": true, "do": true, "das": true, "dos": true, "e": true, "&": true}
	var letras []rune
	for _, palavra := range strings.Fields(nome) {
		if conectivos[strings.ToLower(palavra)] {
			continue
		}
		for _, r := range palavra {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				letras = append(letras, unicode.ToUpper(r))
				break
			}
		}
		if len(letras) == 2 {
			break
		}
	}
	if len(letras) == 0 {
		return "?"
	}
	return string(letras)
}

// sementeDoNome é um hash estável (FNV-1a) que escolhe as formas.
func sementeDoNome(nome string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(strings.TrimSpace(nome))))
	return h.Sum32()
}

// Forma descreve a construção geométrica escolhida para o monograma.
type Forma struct {
	Nome      string `json:"nome"`      // ex.: "arco + barra"
	Descricao string `json:"descricao"` // leitura da construção
}

var formas = []Forma{
	{"arco + barra", "semicírculo aberto cortado por barra horizontal — porta e horizonte"},
	{"círculo partido", "disco dividido ao meio — sol nascendo / xícara vista de cima"},
	{"triângulo + ponto", "triângulo de telhado com ponto de fuga — abrigo e foco"},
	{"quadrado girado", "losango inscrito no quadrado da grade — placa de letreiro"},
	{"anel + cunha", "anel espesso com cunha removida — carimbo gasto no canto"},
	{"escada de blocos", "três blocos ascendentes — degraus, crescimento"},
}

// FormaDoNome escolhe a forma pela semente do nome.
func FormaDoNome(nome string) Forma { return formas[sementeDoNome(nome)%uint32(len(formas))] }

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// desenhoForma devolve o SVG interno da forma geométrica (caixa 0..200),
// nas cores principal (a) e de apoio (b).
func desenhoForma(forma Forma, a, b string) string {
	switch forma.Nome {
	case "arco + barra":
		return fmt.Sprintf(`<path d="M30 150 A70 70 0 0 1 170 150 Z" fill="%s"/><rect x="18" y="150" width="164" height="14" fill="%s"/>`, a, b)
	case "círculo partido":
		return fmt.Sprintf(`<path d="M100 25 A75 75 0 0 1 100 175 Z" fill="%s"/><path d="M100 25 A75 75 0 0 0 100 175 Z" fill="%s" opacity="0.35"/>`, a, b)
	case "triângulo + ponto":
		return fmt.Sprintf(`<path d="M100 30 L172 165 L28 165 Z" fill="%s"/><circle cx="100" cy="128" r="17" fill="%s"/>`, a, b)
	case "quadrado girado":
		return fmt.Sprintf(`<rect x="42" y="42" width="116" height="116" fill="none" stroke="%s" stroke-width="13"/><path d="M100 42 L158 100 L100 158 L42 100 Z" fill="%s"/>`, b, a)
	case "anel + cunha":
		return fmt.Sprintf(`<circle cx="100" cy="100" r="62" fill="none" stroke="%s" stroke-width="30"/><path d="M100 100 L175 55 L175 145 Z" fill="%s"/>`, a, b)
	default: // escada de blocos
		return fmt.Sprintf(`<rect x="30" y="128" width="44" height="44" fill="%s"/><rect x="78" y="92" width="44" height="80" fill="%s"/><rect x="126" y="52" width="44" height="120" fill="%s" opacity="0.75"/>`, b, a, a)
	}
}

// MonogramaSVG gera o logo: forma geométrica + iniciais sobre a grade
// de construção (círculos-guia e eixos), como prova de ateliê.
// Caixa 200×200, fundo transparente. Determinístico.
func MonogramaSVG(nome string, paleta []Amostra, comGrade bool) string {
	forma := FormaDoNome(nome)
	a, b := paleta[0].Hex, paleta[1].Hex
	tinta := paleta[4].Hex
	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200" role="img">`)
	sb.WriteString(fmt.Sprintf("<title>Monograma %s — %s</title>", escaparXML(Iniciais(nome)), escaparXML(nome)))
	if comGrade {
		sb.WriteString(`<g stroke="#9b8b74" stroke-width="0.8" fill="none" opacity="0.65">` +
			`<circle cx="100" cy="100" r="75"/><circle cx="100" cy="100" r="50"/><circle cx="100" cy="100" r="25"/>` +
			`<line x1="100" y1="8" x2="100" y2="192"/><line x1="8" y1="100" x2="192" y2="100"/>` +
			`<rect x="25" y="25" width="150" height="150" stroke-dasharray="4 4"/></g>`)
	}
	sb.WriteString(desenhoForma(forma, a, b))
	// Iniciais em faixa inferior, como assinatura do carimbo.
	sb.WriteString(fmt.Sprintf(`<text x="100" y="196" text-anchor="middle" font-family="Georgia, 'Times New Roman', serif" font-size="21" letter-spacing="6" fill="%s">%s</text>`,
		tinta, escaparXML(Iniciais(nome))))
	sb.WriteString(`</svg>`)
	return sb.String()
}

// Degrau é um tamanho da escala tipográfica modular.
type Degrau struct {
	Nome string  `json:"nome"`
	Px   float64 `json:"px"`
	Rem  float64 `json:"rem"`
	Uso  string  `json:"uso"`
}

// EscalaTipografica: razão 1.25 (terça maior) sobre base 16px.
func EscalaTipografica() []Degrau {
	nomes := []struct{ nome, uso string }{
		{"legenda", "notas, carimbos, rodapés"},
		{"texto", "corpo de leitura"},
		{"destaque", "chamadas e preços"},
		{"subtítulo", "seções da folha"},
		{"título", "nome da marca em cartaz"},
		{"letreiro", "fachada e capa"},
	}
	razao, base := 1.25, 16.0
	degraus := make([]Degrau, len(nomes))
	for i, n := range nomes {
		px := base * math.Pow(razao, float64(i-1))
		degraus[i] = Degrau{n.nome, arred1(px), math.Round(px/16*1000) / 1000, n.uso}
	}
	return degraus
}

// --- nomes e slogans por morfemas, com semente (LCG próprio) ---

type lcg struct{ estado uint32 }

func (g *lcg) proximo(n int) int {
	g.estado = g.estado*1664525 + 1013904223
	return int((g.estado >> 16) % uint32(n))
}

var (
	morfemasInicio = []string{"Aurora", "Bruma", "Cais", "Duna", "Estrela", "Farol", "Girassol", "Horizonte", "Ilha", "Jardim", "Lume", "Maré", "Nuvem", "Oficina", "Pedra", "Quintal", "Rio", "Serra", "Terra", "Vela"}
	morfemasFim    = []string{"& Filhos", "Ateliê", "Café", "Casa", "Coletivo", "Estúdio", "Forja", "Laboratório", "Livraria", "Mercado", "Oficina", "Padaria", "Papelaria", "Quintal", "Taller", "Torra"}
	moldesSlogan   = []string{
		"O %s feito à mão, todos os dias.",
		"Onde o %s encontra o seu tempo.",
		"O %s com cheiro de manhã.",
		"Pequeno por fora, grande no %s.",
		"O %s sem pressa, do seu jeito.",
		"A casa do %s bem-feito.",
	}
	temasSlogan = []string{"café", "pão", "papel", "ofício", "bairro", "detalhe", "letreiro"}
)

// Sugestao é um nome + slogan gerados.
type Sugestao struct {
	Nome   string `json:"nome"`
	Slogan string `json:"slogan"`
}

// SugerirNomes gera n combinações determinísticas a partir da semente.
func SugerirNomes(semente uint32, n int) []Sugestao {
	if n < 1 {
		n = 1
	}
	if n > 24 {
		n = 24
	}
	g := &lcg{estado: semente*2654435761 + 97}
	vistos := map[string]bool{}
	var saida []Sugestao
	for len(saida) < n {
		nome := morfemasInicio[g.proximo(len(morfemasInicio))] + " " + morfemasFim[g.proximo(len(morfemasFim))]
		if vistos[nome] {
			continue
		}
		vistos[nome] = true
		slogan := fmt.Sprintf(moldesSlogan[g.proximo(len(moldesSlogan))], temasSlogan[g.proximo(len(temasSlogan))])
		saida = append(saida, Sugestao{nome, slogan})
	}
	return saida
}

// Identidade é o pacote completo de uma marca.
type Identidade struct {
	Nome       string     `json:"nome"`
	Iniciais   string     `json:"iniciais"`
	Forma      Forma      `json:"forma"`
	CorBase    string     `json:"cor_base"`
	NomeDaCor  string     `json:"nome_da_cor"`
	Harmonia   string     `json:"harmonia"`
	Paleta     []Amostra  `json:"paleta"`
	Tipografia []Degrau   `json:"tipografia"`
	Sugestoes  []Sugestao `json:"sugestoes"`
	Monograma  string     `json:"monograma_svg"`
	Folha      string     `json:"folha_svg"`
}

// GerarIdentidade monta a identidade completa (pura e determinística).
func GerarIdentidade(nome string, base Cor, harmonia string) (Identidade, error) {
	nome = strings.TrimSpace(nome)
	if nome == "" {
		return Identidade{}, fmt.Errorf("diga o nome da marca (ex.: \"Café Aurora\")")
	}
	if len([]rune(nome)) > 60 {
		return Identidade{}, fmt.Errorf("nome longo demais (máx. 60 caracteres)")
	}
	if harmonia == "" {
		harmonia = "analoga"
	}
	paleta, err := Paleta(base, harmonia)
	if err != nil {
		return Identidade{}, err
	}
	id := Identidade{
		Nome: nome, Iniciais: Iniciais(nome), Forma: FormaDoNome(nome),
		CorBase: base.Hex(), NomeDaCor: NomeCor(base), Harmonia: harmonia,
		Paleta: paleta, Tipografia: EscalaTipografica(),
		Sugestoes: SugerirNomes(sementeDoNome(nome), 6),
	}
	id.Monograma = MonogramaSVG(nome, paleta, true)
	id.Folha = FolhaDeMarca(id)
	return id, nil
}

// FolhaDeMarca é o brand sheet exportável: 820×580 com monograma,
// paleta com contraste, escala tipográfica e slogans.
func FolhaDeMarca(id Identidade) string {
	papel, tinta := id.Paleta[3].Hex, id.Paleta[4].Hex
	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 820 580" role="img">`)
	sb.WriteString(fmt.Sprintf("<title>Folha de marca — %s</title>", escaparXML(id.Nome)))
	sb.WriteString(fmt.Sprintf(`<rect width="820" height="580" fill="%s"/>`, papel))
	sb.WriteString(fmt.Sprintf(`<rect x="18" y="18" width="784" height="544" fill="none" stroke="%s" stroke-width="2"/>`, tinta))
	// Monograma (sem grade na folha final) embutido via <g transform>.
	mono := MonogramaSVG(id.Nome, id.Paleta, false)
	mono = strings.TrimPrefix(mono, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200" role="img">`)
	mono = strings.TrimSuffix(mono, `</svg>`)
	// remove o <title> interno
	if i := strings.Index(mono, "</title>"); i >= 0 {
		mono = mono[i+len("</title>"):]
	}
	sb.WriteString(fmt.Sprintf(`<g transform="translate(48,44) scale(1.35)">%s</g>`, mono))
	sb.WriteString(fmt.Sprintf(`<text x="48" y="360" font-family="Georgia, serif" font-size="34" fill="%s">%s</text>`, tinta, escaparXML(id.Nome)))
	sb.WriteString(fmt.Sprintf(`<text x="48" y="390" font-family="Georgia, serif" font-style="italic" font-size="16" fill="%s">%s · forma: %s</text>`,
		tinta, escaparXML(id.Sugestoes[0].Slogan), escaparXML(id.Forma.Nome)))
	sb.WriteString(fmt.Sprintf(`<text x="48" y="418" font-size="12" fill="%s">cor base %s (%s) · harmonia %s · iniciais %s</text>`,
		tinta, id.CorBase, escaparXML(id.NomeDaCor), escaparXML(id.Harmonia), escaparXML(id.Iniciais)))
	// Amostras da paleta em coluna à direita.
	for i, a := range id.Paleta {
		y := 48 + i*86
		sb.WriteString(fmt.Sprintf(`<rect x="430" y="%d" width="120" height="64" fill="%s" stroke="%s"/>`, y, a.Hex, tinta))
		sb.WriteString(fmt.Sprintf(`<text x="566" y="%d" font-size="15" fill="%s">%s — %s</text>`, y+22, tinta, escaparXML(a.Nome), escaparXML(a.Papel)))
		sb.WriteString(fmt.Sprintf(`<text x="566" y="%d" font-family="monospace" font-size="13" fill="%s">%s · contraste/branco %.2f (%s)</text>`,
			y+44, tinta, a.Hex, a.ContrasteBranco, a.NivelBranco))
	}
	// Escala tipográfica no rodapé.
	x := 48.0
	for _, d := range id.Tipografia {
		sb.WriteString(fmt.Sprintf(`<text x="%.0f" y="512" font-family="Georgia, serif" font-size="%.1f" fill="%s">Ag</text>`, x, d.Px, tinta))
		sb.WriteString(fmt.Sprintf(`<text x="%.0f" y="532" font-size="10" fill="%s">%s %.1fpx</text>`, x, tinta, escaparXML(d.Nome), d.Px))
		x += d.Px*1.9 + 26
	}
	sb.WriteString(fmt.Sprintf(`<text x="48" y="552" font-size="11" fill="%s">ARA 804 · Design de Marcas — folha gerada localmente, sem nuvem.</text>`, tinta))
	sb.WriteString(`</svg>`)
	return sb.String()
}
