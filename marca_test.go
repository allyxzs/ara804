package main

import (
	"math"
	"strings"
	"testing"
)

func TestParseHex(t *testing.T) {
	c, err := ParseHex("#C7512C")
	if err != nil || c != (Cor{0xC7, 0x51, 0x2C}) || c.Hex() != "#C7512C" {
		t.Fatalf("ParseHex #C7512C = %v, %v", c, err)
	}
	if c2, _ := ParseHex("abc"); c2.Hex() != "#AABBCC" {
		t.Fatalf("forma curta: %s", c2.Hex())
	}
	for _, ruim := range []string{"", "#12345", "#GGGGGG", "vermelho"} {
		if _, err := ParseHex(ruim); err == nil {
			t.Fatalf("ParseHex(%q) devia falhar", ruim)
		}
	}
}

func TestContrasteWCAG(t *testing.T) {
	if got := Contraste(preto, branco); math.Abs(got-21) > 0.01 {
		t.Fatalf("preto×branco = %.3f, esperado 21", got)
	}
	if got := Contraste(branco, branco); math.Abs(got-1) > 0.001 {
		t.Fatalf("branco×branco = %.3f, esperado 1", got)
	}
	if NivelWCAG(7.2) != "AAA" || NivelWCAG(4.6) != "AA" || NivelWCAG(3.1) != "AA grande" || NivelWCAG(2) != "insuficiente" {
		t.Fatal("níveis WCAG errados")
	}
}

func TestHSLIdaEVolta(t *testing.T) {
	for _, hex := range []string{"#C7512C", "#1D6F5F", "#F2C14E", "#33415C", "#000000", "#FFFFFF"} {
		c, _ := ParseHex(hex)
		h, s, l := c.HSL()
		if volta := DeHSL(h, s, l).Hex(); volta != hex {
			t.Fatalf("%s → HSL → %s", hex, volta)
		}
	}
}

func TestHarmonias(t *testing.T) {
	base, _ := ParseHex("#C7512C") // matiz ≈ 14,6°
	hBase, _, _ := base.HSL()
	analoga, err := Paleta(base, "analoga")
	if err != nil || len(analoga) != 5 {
		t.Fatalf("análoga: %v amostras, %v", len(analoga), err)
	}
	if d := math.Abs(analoga[1].Matiz - (hBase + 330)); d > 1.5 && math.Abs(analoga[1].Matiz-(hBase-30+360)) > 1.5 {
		t.Fatalf("vizinha fria fora de -30°: base %.1f vizinha %.1f", hBase, analoga[1].Matiz)
	}
	comp, _ := Paleta(base, "complementar")
	esperado := math.Mod(hBase+180, 360)
	if math.Abs(comp[1].Matiz-esperado) > 1.5 {
		t.Fatalf("complementar: matiz %.1f, esperado %.1f", comp[1].Matiz, esperado)
	}
	tri, _ := Paleta(base, "triadica")
	if math.Abs(tri[1].Matiz-math.Mod(hBase+120, 360)) > 1.5 ||
		math.Abs(tri[2].Matiz-math.Mod(hBase+240, 360)) > 1.5 {
		t.Fatalf("triádica fora: %.1f %.1f", tri[1].Matiz, tri[2].Matiz)
	}
	if _, err := Paleta(base, "quadrada"); err == nil {
		t.Fatal("harmonia desconhecida devia falhar")
	}
	// Papel (fundo claro) precisa de texto preto; tinta (escura), branco.
	if analoga[3].TextoRecomendado != "#000000" || analoga[4].TextoRecomendado != "#FFFFFF" {
		t.Fatalf("texto recomendado: papel %s tinta %s", analoga[3].TextoRecomendado, analoga[4].TextoRecomendado)
	}
}

func TestIniciaisEForma(t *testing.T) {
	casos := map[string]string{
		"Café Aurora": "CA", "Padaria do Zé": "PZ", "Lume": "L",
		"Estúdio & Filhos": "EF", "  rio  azul ": "RA",
	}
	for nome, esperado := range casos {
		if got := Iniciais(nome); got != esperado {
			t.Fatalf("Iniciais(%q) = %q, esperado %q", nome, got, esperado)
		}
	}
	if FormaDoNome("Café Aurora") != FormaDoNome("Café Aurora") {
		t.Fatal("forma não determinística")
	}
}

func TestMonogramaEFolha(t *testing.T) {
	id := identidadeDemo()
	if !strings.Contains(id.Monograma, ">CA</text>") {
		t.Fatal("monograma sem as iniciais CA")
	}
	if !strings.Contains(id.Monograma, "stroke-dasharray") {
		t.Fatal("monograma sem grade de construção")
	}
	if !strings.Contains(id.Monograma, id.Paleta[0].Hex) {
		t.Fatal("monograma sem a cor base")
	}
	for _, trecho := range []string{"Folha de marca", "Café Aurora", id.Paleta[0].Hex, "contraste/branco", "Ag"} {
		if !strings.Contains(id.Folha, trecho) {
			t.Fatalf("folha sem %q", trecho)
		}
	}
	// Determinismo byte a byte.
	if outra := identidadeDemo(); outra.Monograma != id.Monograma || outra.Folha != id.Folha {
		t.Fatal("identidade da demo não é determinística")
	}
}

func TestEscalaTipografica(t *testing.T) {
	esc := EscalaTipografica()
	if len(esc) != 6 || esc[1].Px != 16 {
		t.Fatalf("escala: %+v", esc)
	}
	for i := 1; i < len(esc); i++ {
		razao := esc[i].Px / esc[i-1].Px
		if math.Abs(razao-1.25) > 0.02 {
			t.Fatalf("razão %s→%s = %.3f", esc[i-1].Nome, esc[i].Nome, razao)
		}
	}
}

func TestNomesComSemente(t *testing.T) {
	a := SugerirNomes(804, 8)
	b := SugerirNomes(804, 8)
	if len(a) != 8 {
		t.Fatalf("esperava 8 sugestões, veio %d", len(a))
	}
	vistos := map[string]bool{}
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("sugestões não determinísticas")
		}
		if vistos[a[i].Nome] {
			t.Fatalf("nome repetido: %s", a[i].Nome)
		}
		vistos[a[i].Nome] = true
		if !strings.HasSuffix(a[i].Slogan, ".") {
			t.Fatalf("slogan sem ponto: %q", a[i].Slogan)
		}
	}
}

func TestDemoEGrafico(t *testing.T) {
	demo := rodarDemo()
	for _, trecho := range []string{"Café Aurora", "#C7512C", "Paleta", "Escala tipográfica", "Tudo local"} {
		if !strings.Contains(demo, trecho) {
			t.Fatalf("demo sem %q", trecho)
		}
	}
	if rodarDemo() != demo {
		t.Fatal("demo não determinística")
	}
	g := graficoSVG()
	if g != graficoSVG() || !strings.Contains(g, "Leque de tintas") {
		t.Fatal("gráfico não determinístico ou sem título")
	}
	for _, a := range identidadeDemo().Paleta {
		if !strings.Contains(g, a.Hex) {
			t.Fatalf("gráfico sem a amostra %s", a.Hex)
		}
	}
}

func TestIdentidadeInvalida(t *testing.T) {
	base, _ := ParseHex("#C7512C")
	if _, err := GerarIdentidade("  ", base, "analoga"); err == nil {
		t.Fatal("nome vazio devia falhar")
	}
	if _, err := GerarIdentidade("X", base, "arco-íris"); err == nil {
		t.Fatal("harmonia inválida devia falhar")
	}
}
