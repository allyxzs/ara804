package main

// cor.go — cor de verdade: hex ↔ RGB ↔ HSL, harmonias clássicas
// (análoga, complementar, triádica) e contraste WCAG 2.x calculado
// pela luminância relativa. Só biblioteca padrão.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Cor é um RGB de 8 bits por canal.
type Cor struct{ R, G, B uint8 }

// ParseHex aceita "#RGB", "RGB", "#RRGGBB" e "RRGGBB".
func ParseHex(s string) (Cor, error) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "#"))
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return Cor{}, fmt.Errorf("cor inválida %q: use #RRGGBB (ex.: #C7512C)", s)
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return Cor{}, fmt.Errorf("cor inválida %q: só dígitos hexadecimais", s)
	}
	return Cor{uint8(n >> 16), uint8(n >> 8), uint8(n)}, nil
}

// Hex devolve "#RRGGBB" em maiúsculas.
func (c Cor) Hex() string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// HSL devolve matiz em graus [0,360), saturação e luminosidade [0,1].
func (c Cor) HSL() (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx := math.Max(r, math.Max(g, b))
	mn := math.Min(r, math.Min(g, b))
	l = (mx + mn) / 2
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, l
}

// DeHSL constrói uma Cor a partir de matiz (graus), saturação e luminosidade.
func DeHSL(h, s, l float64) Cor {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	s = limitar(s, 0, 1)
	l = limitar(l, 0, 1)
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return Cor{canal(r + m), canal(g + m), canal(b + m)}
}

func canal(v float64) uint8 { return uint8(math.Round(limitar(v, 0, 1) * 255)) }
func limitar(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// Luminancia é a luminância relativa WCAG (sRGB linearizado).
func (c Cor) Luminancia() float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// Contraste é a razão de contraste WCAG entre duas cores (1 a 21).
func Contraste(a, b Cor) float64 {
	la, lb := a.Luminancia(), b.Luminancia()
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// NivelWCAG classifica uma razão: AAA ≥ 7, AA ≥ 4.5, AA grande ≥ 3.
func NivelWCAG(razao float64) string {
	switch {
	case razao >= 7:
		return "AAA"
	case razao >= 4.5:
		return "AA"
	case razao >= 3:
		return "AA grande"
	default:
		return "insuficiente"
	}
}

// Amostra é uma cor da paleta com papel e contraste medido.
type Amostra struct {
	Nome             string  `json:"nome"`
	Papel            string  `json:"papel"`
	Hex              string  `json:"hex"`
	Matiz            float64 `json:"matiz_graus"`
	ContrasteBranco  float64 `json:"contraste_sobre_branco"`
	ContrastePreto   float64 `json:"contraste_sobre_preto"`
	NivelBranco      string  `json:"nivel_sobre_branco"`
	TextoRecomendado string  `json:"texto_recomendado"`
}

var (
	branco = Cor{255, 255, 255}
	preto  = Cor{0, 0, 0}
)

func amostra(nome, papel string, c Cor) Amostra {
	h, _, _ := c.HSL()
	cb := Contraste(c, branco)
	cp := Contraste(c, preto)
	texto := "#FFFFFF"
	if cp > cb {
		texto = "#000000"
	}
	return Amostra{
		Nome: nome, Papel: papel, Hex: c.Hex(), Matiz: arred1(h),
		ContrasteBranco: arred2(cb), ContrastePreto: arred2(cp),
		NivelBranco: NivelWCAG(cb), TextoRecomendado: texto,
	}
}

func arred1(v float64) float64 { return math.Round(v*10) / 10 }
func arred2(v float64) float64 { return math.Round(v*100) / 100 }

// Harmonias aceitas.
var Harmonias = []string{"analoga", "complementar", "triadica"}

// Paleta gera 5 amostras a partir da cor base segundo a harmonia:
// a base, os matizes parceiros e versões clara/escura da base
// (papéis de fundo e tinta). Determinística.
func Paleta(base Cor, harmonia string) ([]Amostra, error) {
	h, s, l := base.HSL()
	if s < 0.08 { // cinza quase neutro: dá um mínimo de saturação aos parceiros
		s = 0.35
	}
	var parceiros []struct {
		nome, papel string
		cor         Cor
	}
	switch strings.ToLower(strings.TrimSpace(harmonia)) {
	case "analoga", "análoga", "":
		parceiros = []struct {
			nome, papel string
			cor         Cor
		}{
			{"Vizinha fria", "apoio", DeHSL(h-30, s, l)},
			{"Vizinha quente", "destaque", DeHSL(h+30, s, l)},
		}
	case "complementar":
		parceiros = []struct {
			nome, papel string
			cor         Cor
		}{
			{"Complementar", "destaque", DeHSL(h+180, s, l)},
			{"Complementar suave", "apoio", DeHSL(h+180, s*0.55, limitar(l+0.18, 0, 0.85))},
		}
	case "triadica", "triádica":
		parceiros = []struct {
			nome, papel string
			cor         Cor
		}{
			{"Tríade +120°", "destaque", DeHSL(h+120, s, l)},
			{"Tríade +240°", "apoio", DeHSL(h+240, s, l)},
		}
	default:
		return nil, fmt.Errorf("harmonia desconhecida %q: use analoga, complementar ou triadica", harmonia)
	}
	clara := DeHSL(h, math.Max(s*0.45, 0.12), 0.93)
	escura := DeHSL(h, math.Max(s, 0.25), 0.16)
	return []Amostra{
		amostra("Base", "principal", base),
		amostra(parceiros[0].nome, parceiros[0].papel, parceiros[0].cor),
		amostra(parceiros[1].nome, parceiros[1].papel, parceiros[1].cor),
		amostra("Papel", "fundo", clara),
		amostra("Tinta", "texto", escura),
	}, nil
}

// NomeCor dá um nome de tinta aproximado pelo matiz (como catálogo de amostras).
func NomeCor(c Cor) string {
	h, s, l := c.HSL()
	if s < 0.1 {
		if l > 0.85 {
			return "branco quebrado"
		}
		if l < 0.15 {
			return "preto de fumo"
		}
		return "cinza de grafite"
	}
	familias := []struct {
		ate  float64
		nome string
	}{
		{15, "vermelho telha"}, {45, "laranja queimado"}, {70, "amarelo ocre"},
		{95, "verde limão"}, {150, "verde folha"}, {185, "verde-azulado"},
		{215, "azul céu"}, {255, "azul anil"}, {290, "violeta"},
		{330, "magenta"}, {361, "vermelho carmim"},
	}
	for _, f := range familias {
		if h < f.ate {
			return f.nome
		}
	}
	return "vermelho carmim"
}
