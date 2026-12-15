package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Oferta é um preço que VOCÊ anotou (etiqueta, folheto, site). O ARA 541
// não busca preço ao vivo nem finge IA: ele normaliza e compara o que
// você informou, 100% local.
type Oferta struct {
	Produto    string  `json:"produto"`
	Loja       string  `json:"loja"`
	Preco      float64 `json:"preco"`      // R$ da embalagem
	Quantidade float64 `json:"quantidade"` // tamanho da embalagem
	Unidade    string  `json:"unidade"`    // kg, g, L, ml, un
}

// base devolve (quantidade na unidade-base, nome da base): kg, L ou un.
func (o Oferta) base() (float64, string, error) {
	if o.Quantidade <= 0 {
		return 0, "", fmt.Errorf("quantidade deve ser positiva: %s", o.Produto)
	}
	if o.Preco < 0 {
		return 0, "", fmt.Errorf("preço negativo: %s", o.Produto)
	}
	switch strings.ToLower(strings.TrimSpace(o.Unidade)) {
	case "kg":
		return o.Quantidade, "kg", nil
	case "g":
		return o.Quantidade / 1000, "kg", nil
	case "l":
		return o.Quantidade, "L", nil
	case "ml":
		return o.Quantidade / 1000, "L", nil
	case "un", "und", "unidade", "unidades":
		return o.Quantidade, "un", nil
	}
	return 0, "", fmt.Errorf("unidade desconhecida %q (use kg, g, L, ml ou un)", o.Unidade)
}

// PrecoUnitario é o número que a etiqueta grande esconde: R$ por kg/L/un.
func (o Oferta) PrecoUnitario() (float64, string, error) {
	q, base, err := o.base()
	if err != nil {
		return 0, "", err
	}
	return o.Preco / q, base, nil
}

type OfertaAvaliada struct {
	Oferta
	PrecoUnitario float64 `json:"precoUnitario"`
	Base          string  `json:"base"`
	Posicao       int     `json:"posicao"`
	// DiferencaPct em relação à melhor oferta do mesmo produto (0 = melhor).
	DiferencaPct float64 `json:"diferencaPct"`
}

type GrupoProduto struct {
	Produto          string           `json:"produto"`
	Base             string           `json:"base"`
	Ofertas          []OfertaAvaliada `json:"ofertas"`
	MelhorLoja       string           `json:"melhorLoja"`
	MelhorUnitario   float64          `json:"melhorUnitario"`
	PiorUnitario     float64          `json:"piorUnitario"`
	EconomiaPct      float64          `json:"economiaPct"` // melhor vs pior
	PrecoMedioUnit   float64          `json:"precoMedioUnitario"`
	Armadilha        bool             `json:"armadilha"` // embalagem maior, unitário pior
	ArmadilhaDetalhe string           `json:"armadilhaDetalhe,omitempty"`
}

// Comparar agrupa por produto (caixa-insensível), ordena pelo preço
// unitário e sinaliza a armadilha clássica: o pacote "econômico" grande
// que sai mais caro por kg do que o pequeno.
func Comparar(ofertas []Oferta) ([]GrupoProduto, error) {
	if len(ofertas) == 0 {
		return nil, fmt.Errorf("nenhuma oferta informada")
	}
	grupos := map[string]*GrupoProduto{}
	var ordem []string
	for _, o := range ofertas {
		o.Produto = strings.TrimSpace(o.Produto)
		o.Loja = strings.TrimSpace(o.Loja)
		if o.Produto == "" || o.Loja == "" {
			return nil, fmt.Errorf("produto e loja são obrigatórios")
		}
		unit, base, err := o.PrecoUnitario()
		if err != nil {
			return nil, err
		}
		chave := strings.ToLower(o.Produto)
		g, ok := grupos[chave]
		if !ok {
			g = &GrupoProduto{Produto: o.Produto, Base: base}
			grupos[chave] = g
			ordem = append(ordem, chave)
		}
		if g.Base != base {
			return nil, fmt.Errorf("unidades incompatíveis para %s (%s x %s)", o.Produto, g.Base, base)
		}
		g.Ofertas = append(g.Ofertas, OfertaAvaliada{Oferta: o, PrecoUnitario: arred(unit, 4), Base: base})
	}
	sort.Strings(ordem)
	saida := make([]GrupoProduto, 0, len(ordem))
	for _, chave := range ordem {
		g := grupos[chave]
		sort.SliceStable(g.Ofertas, func(i, j int) bool {
			if g.Ofertas[i].PrecoUnitario != g.Ofertas[j].PrecoUnitario {
				return g.Ofertas[i].PrecoUnitario < g.Ofertas[j].PrecoUnitario
			}
			return g.Ofertas[i].Loja < g.Ofertas[j].Loja
		})
		melhor := g.Ofertas[0].PrecoUnitario
		pior := g.Ofertas[len(g.Ofertas)-1].PrecoUnitario
		soma := 0.0
		for i := range g.Ofertas {
			g.Ofertas[i].Posicao = i + 1
			if melhor > 0 {
				g.Ofertas[i].DiferencaPct = arred((g.Ofertas[i].PrecoUnitario/melhor-1)*100, 1)
			}
			soma += g.Ofertas[i].PrecoUnitario
		}
		g.MelhorLoja = g.Ofertas[0].Loja
		g.MelhorUnitario = melhor
		g.PiorUnitario = pior
		g.PrecoMedioUnit = arred(soma/float64(len(g.Ofertas)), 4)
		if pior > 0 {
			g.EconomiaPct = arred((1-melhor/pior)*100, 1)
		}
		// Armadilha: a maior embalagem não é a de menor unitário.
		maior := g.Ofertas[0]
		for _, oa := range g.Ofertas {
			q, _, _ := oa.base()
			qm, _, _ := maior.base()
			if q > qm {
				maior = oa
			}
		}
		if len(g.Ofertas) > 1 && maior.Posicao != 1 {
			g.Armadilha = true
			g.ArmadilhaDetalhe = fmt.Sprintf("a embalagem maior (%s, %s) sai %s%% mais cara por %s que a melhor",
				maior.Loja, formatarQtd(maior.Oferta), fmtNum(maior.DiferencaPct, 1), g.Base)
		}
		saida = append(saida, *g)
	}
	return saida, nil
}

func formatarQtd(o Oferta) string {
	return fmtNum(o.Quantidade, -1) + " " + strings.ToLower(o.Unidade)
}

// ItemCesta: quanto você quer levar, na unidade-base (kg, L ou un).
type ItemCesta struct {
	Produto    string  `json:"produto"`
	Quantidade float64 `json:"quantidade"`
}

type CustoLoja struct {
	Loja     string   `json:"loja"`
	Completa bool     `json:"completa"`
	Faltando []string `json:"faltando,omitempty"`
	Total    float64  `json:"total"`
	Itens    int      `json:"itens"`
}

type ResultadoCesta struct {
	PorLoja     []CustoLoja `json:"porLoja"`
	MelhorLoja  string      `json:"melhorLojaUnica,omitempty"`
	MelhorTotal float64     `json:"melhorTotalLojaUnica,omitempty"`
	// Mix: comprar cada item onde ele é mais barato (pode exigir 2+ lojas).
	MixTotal    float64  `json:"mixTotal"`
	MixLojas    []string `json:"mixLojas"`
	EconomiaMix float64  `json:"economiaMixVsLojaUnica"`
}

// Cesta calcula o custo da lista em cada loja (só conta loja completa no
// ranking de loja única) e o mix ótimo item a item. Preço estimado pela
// proporção do unitário — embalagens reais podem arredondar para cima.
func Cesta(ofertas []Oferta, itens []ItemCesta) (ResultadoCesta, error) {
	grupos, err := Comparar(ofertas)
	if err != nil {
		return ResultadoCesta{}, err
	}
	if len(itens) == 0 {
		return ResultadoCesta{}, fmt.Errorf("cesta vazia")
	}
	porProduto := map[string]GrupoProduto{}
	lojas := map[string]bool{}
	for _, g := range grupos {
		porProduto[strings.ToLower(g.Produto)] = g
		for _, oa := range g.Ofertas {
			lojas[oa.Loja] = true
		}
	}
	var nomesLojas []string
	for l := range lojas {
		nomesLojas = append(nomesLojas, l)
	}
	sort.Strings(nomesLojas)

	res := ResultadoCesta{}
	mixLojas := map[string]bool{}
	for _, item := range itens {
		if item.Quantidade <= 0 {
			return ResultadoCesta{}, fmt.Errorf("quantidade da cesta deve ser positiva: %s", item.Produto)
		}
		g, ok := porProduto[strings.ToLower(strings.TrimSpace(item.Produto))]
		if !ok {
			return ResultadoCesta{}, fmt.Errorf("produto da cesta sem oferta: %s", item.Produto)
		}
		melhor := g.Ofertas[0]
		res.MixTotal += melhor.PrecoUnitario * item.Quantidade
		mixLojas[melhor.Loja] = true
	}
	res.MixTotal = arred(res.MixTotal, 2)
	for l := range mixLojas {
		res.MixLojas = append(res.MixLojas, l)
	}
	sort.Strings(res.MixLojas)

	for _, loja := range nomesLojas {
		cl := CustoLoja{Loja: loja, Completa: true}
		for _, item := range itens {
			g := porProduto[strings.ToLower(strings.TrimSpace(item.Produto))]
			achou := false
			for _, oa := range g.Ofertas {
				if oa.Loja == loja {
					cl.Total += oa.PrecoUnitario * item.Quantidade
					cl.Itens++
					achou = true
					break // ofertas já ordenadas: primeira da loja é a melhor dela
				}
			}
			if !achou {
				cl.Completa = false
				cl.Faltando = append(cl.Faltando, item.Produto)
			}
		}
		cl.Total = arred(cl.Total, 2)
		res.PorLoja = append(res.PorLoja, cl)
	}
	sort.SliceStable(res.PorLoja, func(i, j int) bool {
		if res.PorLoja[i].Completa != res.PorLoja[j].Completa {
			return res.PorLoja[i].Completa
		}
		return res.PorLoja[i].Total < res.PorLoja[j].Total
	})
	for _, cl := range res.PorLoja {
		if cl.Completa {
			res.MelhorLoja = cl.Loja
			res.MelhorTotal = cl.Total
			break
		}
	}
	if res.MelhorTotal > 0 {
		res.EconomiaMix = arred(res.MelhorTotal-res.MixTotal, 2)
	}
	return res, nil
}

// LerCSV lê ofertas no formato produto;loja;preco;quantidade;unidade
// (aceita vírgula decimal e linhas começando com #).
func LerCSV(texto string) ([]Oferta, error) {
	var ofertas []Oferta
	for n, linha := range strings.Split(texto, "\n") {
		linha = strings.TrimSpace(linha)
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		partes := strings.Split(linha, ";")
		if len(partes) != 5 {
			return nil, fmt.Errorf("linha %d: esperados 5 campos separados por ;", n+1)
		}
		if strings.EqualFold(strings.TrimSpace(partes[0]), "produto") {
			continue // cabeçalho
		}
		preco, err := numeroBR(partes[2])
		if err != nil {
			return nil, fmt.Errorf("linha %d: preço inválido %q", n+1, partes[2])
		}
		qtd, err := numeroBR(partes[3])
		if err != nil {
			return nil, fmt.Errorf("linha %d: quantidade inválida %q", n+1, partes[3])
		}
		ofertas = append(ofertas, Oferta{
			Produto: strings.TrimSpace(partes[0]), Loja: strings.TrimSpace(partes[1]),
			Preco: preco, Quantidade: qtd, Unidade: strings.TrimSpace(partes[4]),
		})
	}
	if len(ofertas) == 0 {
		return nil, fmt.Errorf("nenhuma oferta no arquivo")
	}
	return ofertas, nil
}

func numeroBR(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "R$", ""))
	if strings.Contains(s, ",") { // pt-BR: ponto é milhar, vírgula é decimal
		s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
	}
	return strconv.ParseFloat(s, 64)
}

func arred(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

// fmtNum formata em pt-BR; casas=-1 remove zeros à direita.
func fmtNum(v float64, casas int) string {
	if casas < 0 {
		s := strconv.FormatFloat(v, 'f', 3, 64)
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		return strings.ReplaceAll(s, ".", ",")
	}
	return strings.ReplaceAll(strconv.FormatFloat(v, 'f', casas, 64), ".", ",")
}

func fmtReais(v float64) string { return "R$ " + fmtNum(v, 2) }
