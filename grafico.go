package main

// grafico.go — assets/grafico.svg gerado pelo próprio código: o leque
// de amostras da paleta da demo aberto sobre a mesa, com o contraste
// WCAG de cada tinta anotado. Determinístico byte a byte.

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	id := identidadeDemo()
	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 820 460" role="img">` + "\n")
	sb.WriteString("<title>Leque de paleta do Café Aurora (demo) com contraste WCAG</title>\n")
	// Mesa de papel kraft.
	sb.WriteString(`<rect width="820" height="460" fill="#c8a878"/>` + "\n")
	sb.WriteString(`<rect x="14" y="14" width="792" height="432" fill="#d3b489" stroke="#8a6b42" stroke-width="2"/>` + "\n")
	sb.WriteString(fmt.Sprintf(`<text x="40" y="58" font-family="Georgia, serif" font-size="27" fill="#3d2c17">Leque de tintas — %s</text>`, escaparXML(id.Nome)) + "\n")
	sb.WriteString(fmt.Sprintf(`<text x="40" y="84" font-size="14" fill="#5a4326">base %s (%s) · harmonia %s · contraste WCAG sobre branco</text>`,
		id.CorBase, escaparXML(id.NomeDaCor), id.Harmonia) + "\n")
	// Leque: 5 amostras girando em torno do rebite (410, 420).
	angulos := []float64{-52, -26, 0, 26, 52}
	for i, a := range id.Paleta {
		sb.WriteString(fmt.Sprintf(`<g transform="rotate(%.0f 410 420)">`, angulos[i]) + "\n")
		sb.WriteString(fmt.Sprintf(`<rect x="362" y="128" width="96" height="292" rx="10" fill="%s" stroke="#3d2c17" stroke-width="1.5"/>`, a.Hex) + "\n")
		sb.WriteString(fmt.Sprintf(`<rect x="362" y="128" width="96" height="86" rx="10" fill="#f7f0df"/>`) + "\n")
		sb.WriteString(fmt.Sprintf(`<text x="410" y="156" text-anchor="middle" font-size="12.5" font-weight="bold" fill="#3d2c17">%s</text>`, escaparXML(a.Nome)) + "\n")
		sb.WriteString(fmt.Sprintf(`<text x="410" y="176" text-anchor="middle" font-family="monospace" font-size="12" fill="#3d2c17">%s</text>`, a.Hex) + "\n")
		sb.WriteString(fmt.Sprintf(`<text x="410" y="196" text-anchor="middle" font-size="11.5" fill="#5a4326">%.2f · %s</text>`, a.ContrasteBranco, a.NivelBranco) + "\n")
		sb.WriteString("</g>\n")
	}
	// Rebite do leque.
	sb.WriteString(`<circle cx="410" cy="420" r="17" fill="#8a6b42" stroke="#3d2c17" stroke-width="2"/><circle cx="410" cy="420" r="6" fill="#3d2c17"/>` + "\n")
	sb.WriteString(`<text x="40" y="432" font-size="12" fill="#5a4326">ARA 804 · Design de Marcas — gráfico gerado pelo próprio código (comando grafico).</text>` + "\n")
	sb.WriteString("</svg>\n")
	return sb.String()
}
