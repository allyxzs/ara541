package main

import (
	"fmt"
	"strings"
)

// OfertasDemo: preços fictícios fixos (determinístico, offline). Nenhum
// preço aqui veio da internet — são etiquetas de exemplo para a conta.
func OfertasDemo() []Oferta {
	return []Oferta{
		{"Arroz branco", "Mercado Sol", 24.90, 5, "kg"},
		{"Arroz branco", "Atacadão Bairro", 5.49, 1, "kg"},
		{"Arroz branco", "Mercado Lua", 26.90, 5, "kg"},
		{"Feijão carioca", "Mercado Sol", 8.99, 1, "kg"},
		{"Feijão carioca", "Atacadão Bairro", 16.50, 2, "kg"},
		{"Feijão carioca", "Mercado Lua", 7.99, 1, "kg"},
		{"Leite integral", "Mercado Sol", 5.29, 1, "L"},
		{"Leite integral", "Atacadão Bairro", 29.88, 6, "L"},
		{"Leite integral", "Mercado Lua", 4.79, 1, "L"},
		{"Café torrado", "Mercado Sol", 18.90, 500, "g"},
		{"Café torrado", "Atacadão Bairro", 33.90, 1, "kg"},
		{"Café torrado", "Mercado Lua", 21.50, 500, "g"},
		{"Azeite", "Mercado Sol", 39.90, 500, "ml"},
		{"Azeite", "Mercado Lua", 44.90, 750, "ml"},
		{"Papel higiênico", "Mercado Sol", 22.90, 12, "un"},
		{"Papel higiênico", "Atacadão Bairro", 9.90, 4, "un"},
		{"Papel higiênico", "Mercado Lua", 17.90, 12, "un"},
	}
}

func CestaDemo() []ItemCesta {
	return []ItemCesta{
		{"Arroz branco", 5}, {"Feijão carioca", 2}, {"Leite integral", 6},
		{"Café torrado", 1}, {"Azeite", 0.5}, {"Papel higiênico", 12},
	}
}

func rodarDemo() string {
	grupos, _ := Comparar(OfertasDemo())
	cesta, _ := Cesta(OfertasDemo(), CestaDemo())
	var b strings.Builder
	b.WriteString("ARA 541 — Compras Inteligentes · demo (preços fictícios, offline)\n")
	b.WriteString("A etiqueta grande mente; o preço por kg/L/unidade, não.\n\n")
	for _, g := range grupos {
		fmt.Fprintf(&b, "%s — melhor: %s a %s/%s (economia de %s%% vs pior)\n",
			g.Produto, g.MelhorLoja, fmtReais(g.MelhorUnitario), g.Base, fmtNum(g.EconomiaPct, 1))
		for _, oa := range g.Ofertas {
			marca := "  "
			if oa.Posicao == 1 {
				marca = "★ "
			}
			fmt.Fprintf(&b, "  %s%d. %-16s %s por %-8s = %s/%s (+%s%%)\n",
				marca, oa.Posicao, oa.Loja, fmtReais(oa.Preco), formatarQtd(oa.Oferta),
				fmtReais(oa.PrecoUnitario), g.Base, fmtNum(oa.DiferencaPct, 1))
		}
		if g.Armadilha {
			fmt.Fprintf(&b, "  ⚠ armadilha: %s\n", g.ArmadilhaDetalhe)
		}
	}
	b.WriteString("\nCesta da semana (5 kg arroz, 2 kg feijão, 6 L leite, 1 kg café, 0,5 L azeite, 12 un papel):\n")
	for _, cl := range cesta.PorLoja {
		if cl.Completa {
			fmt.Fprintf(&b, "  %-16s %s (completa)\n", cl.Loja, fmtReais(cl.Total))
		} else {
			fmt.Fprintf(&b, "  %-16s %s (faltando: %s)\n", cl.Loja, fmtReais(cl.Total), strings.Join(cl.Faltando, ", "))
		}
	}
	fmt.Fprintf(&b, "Melhor loja única: %s — %s\n", cesta.MelhorLoja, fmtReais(cesta.MelhorTotal))
	fmt.Fprintf(&b, "Mix item a item (%s): %s — economia de %s se valer a segunda parada.\n",
		strings.Join(cesta.MixLojas, " + "), fmtReais(cesta.MixTotal), fmtReais(cesta.EconomiaMix))
	b.WriteString("\nPreços são os que você anota: sem busca ao vivo, sem IA, sem sair da máquina.\n")
	return b.String()
}
