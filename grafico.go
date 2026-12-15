package main

import (
	"fmt"
	"sort"
	"strings"
)

// graficoSVG: barras horizontais do preço unitário melhor x pior por
// produto (escala própria por produto, % de economia no rótulo).
// Determinístico byte a byte a partir da demo.
func graficoSVG() string {
	grupos, _ := Comparar(OfertasDemo())
	sort.Slice(grupos, func(i, j int) bool { return grupos[i].EconomiaPct > grupos[j].EconomiaPct })
	const larg, margem = 820, 210
	alt := 92 + len(grupos)*58
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", larg, alt, larg, alt)
	b.WriteString(`<rect width="100%" height="100%" fill="#fff7d6"/>` + "\n")
	b.WriteString(`<text x="28" y="40" font-family="monospace" font-size="22" font-weight="bold" fill="#1c1c1c">ARA 541 · preço por unidade: melhor × pior</text>` + "\n")
	b.WriteString(`<text x="28" y="64" font-family="monospace" font-size="13" fill="#555">demo com preços fictícios · verde = melhor oferta · vermelho = pior</text>` + "\n")
	area := float64(larg - margem - 150)
	for i, g := range grupos {
		y := 92 + i*58
		lMelhor := area * g.MelhorUnitario / g.PiorUnitario
		fmt.Fprintf(&b, `<text x="28" y="%d" font-family="monospace" font-size="14" fill="#1c1c1c">%s</text>`+"\n", y+14, escaparXML(g.Produto))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="15" fill="#2e9e4f"/>`+"\n", margem, y, lMelhor)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="15" fill="#d64545"/>`+"\n", margem, y+19, area)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="12" fill="#1c1c1c">%s/%s</text>`+"\n",
			float64(margem)+lMelhor+8, y+13, fmtReais(g.MelhorUnitario), g.Base)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="12" fill="#1c1c1c">%s/%s · −%s%%</text>`+"\n",
			float64(margem)+area+8, y+32, fmtReais(g.PiorUnitario), g.Base, fmtNum(g.EconomiaPct, 1))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
