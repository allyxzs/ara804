package main

// demo.go — demonstração determinística e offline: a marca fictícia
// "Café Aurora" a partir do laranja queimado #C7512C, harmonia análoga.
// Mesmos valores em qualquer máquina ou clone.

import (
	"fmt"
	"strings"
)

const (
	demoNome     = "Café Aurora"
	demoCor      = "#C7512C"
	demoHarmonia = "analoga"
)

func identidadeDemo() Identidade {
	base, _ := ParseHex(demoCor)
	id, _ := GerarIdentidade(demoNome, base, demoHarmonia)
	return id
}

func rodarDemo() string {
	id := identidadeDemo()
	var sb strings.Builder
	sb.WriteString("ARA 804 — Design de Marcas · prova da mesa (demo determinística)\n")
	sb.WriteString(fmt.Sprintf("Marca fictícia: %s · iniciais %s · forma %q\n", id.Nome, id.Iniciais, id.Forma.Nome))
	sb.WriteString(fmt.Sprintf("  %s\n", id.Forma.Descricao))
	sb.WriteString(fmt.Sprintf("Cor base: %s (%s) · harmonia %s\n\n", id.CorBase, id.NomeDaCor, id.Harmonia))
	sb.WriteString("Paleta (contraste WCAG calculado):\n")
	for _, a := range id.Paleta {
		sb.WriteString(fmt.Sprintf("  %-22s %-10s %s  matiz %5.1f°  sobre branco %5.2f (%s)  sobre preto %5.2f  texto %s\n",
			a.Nome, a.Papel, a.Hex, a.Matiz, a.ContrasteBranco, a.NivelBranco, a.ContrastePreto, a.TextoRecomendado))
	}
	sb.WriteString("\nEscala tipográfica modular (razão 1.25, base 16px):\n")
	for _, d := range id.Tipografia {
		sb.WriteString(fmt.Sprintf("  %-10s %5.1fpx  %.3frem  — %s\n", d.Nome, d.Px, d.Rem, d.Uso))
	}
	sb.WriteString("\nNomes e slogans da mesma semente (morfemas):\n")
	for _, s := range id.Sugestoes {
		sb.WriteString(fmt.Sprintf("  %-24s %s\n", s.Nome, s.Slogan))
	}
	sb.WriteString(fmt.Sprintf("\nMonograma SVG: %d bytes · folha de marca SVG: %d bytes (exportável com `marca`).\n",
		len(id.Monograma), len(id.Folha)))
	sb.WriteString("Tudo local: nenhuma ideia saiu desta mesa.\n")
	return sb.String()
}
