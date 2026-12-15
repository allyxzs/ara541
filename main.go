package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 541 — Compras Inteligentes
A etiqueta grande mente; o preço por kg/L/unidade, não.

Uso:
  ara541 demo                 comparação com preços fictícios (determinística)
  ara541 comparar arquivo.csv suas etiquetas: produto;loja;preco;quantidade;unidade
  ara541 serve [porta]        etiqueta web em http://127.0.0.1:5410 (só local)
  ara541 grafico [arquivo]    gera o SVG melhor × pior (padrão: assets/grafico.svg)
  ara541 --version            mostra a versão
  ara541 --help               esta ajuda

Honestidade: nenhum preço é buscado ao vivo e não há IA — o agente
normaliza (R$ por kg, L ou unidade) e compara os preços que VOCÊ anotou,
100% local e privado.
Exemplo de linha do CSV:  Arroz branco;Mercado Sol;24,90;5;kg
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 541 Compras Inteligentes %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "comparar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "erro: informe o arquivo CSV de ofertas")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		ofertas, err := LerCSV(string(dados))
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		grupos, err := Comparar(ofertas)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		for _, g := range grupos {
			fmt.Printf("%s — melhor: %s a %s/%s (economia de %s%% vs pior)\n",
				g.Produto, g.MelhorLoja, fmtReais(g.MelhorUnitario), g.Base, fmtNum(g.EconomiaPct, 1))
			for _, oa := range g.Ofertas {
				fmt.Printf("  %d. %-20s %s por %-8s = %s/%s (+%s%%)\n", oa.Posicao, oa.Loja,
					fmtReais(oa.Preco), formatarQtd(oa.Oferta), fmtReais(oa.PrecoUnitario), g.Base, fmtNum(oa.DiferencaPct, 1))
			}
			if g.Armadilha {
				fmt.Printf("  ⚠ armadilha: %s\n", g.ArmadilhaDetalhe)
			}
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 5410
		if len(args) > 1 {
			p, err := strconv.Atoi(strings.TrimPrefix(args[1], "--porta="))
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "erro: comando desconhecido:", args[0])
		io.WriteString(os.Stderr, ajuda)
		os.Exit(2)
	}
}
