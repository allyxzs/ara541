package main

import (
	"math"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %v, want %v", nome, got, want)
	}
}

func TestPrecoUnitarioConverteUnidades(t *testing.T) {
	casos := []struct {
		o    Oferta
		unit float64
		base string
	}{
		{Oferta{"Arroz", "A", 24.90, 5, "kg"}, 4.98, "kg"},
		{Oferta{"Café", "A", 18.90, 500, "g"}, 37.80, "kg"},
		{Oferta{"Azeite", "A", 39.90, 500, "ml"}, 79.80, "L"},
		{Oferta{"Leite", "A", 29.88, 6, "L"}, 4.98, "L"},
		{Oferta{"Papel", "A", 17.90, 12, "un"}, 1.4917, "un"},
	}
	for _, c := range casos {
		unit, base, err := c.o.PrecoUnitario()
		if err != nil {
			t.Fatalf("%v: %v", c.o, err)
		}
		perto(t, c.o.Produto, unit, c.unit, 0.001)
		if base != c.base {
			t.Errorf("%s base %s != %s", c.o.Produto, base, c.base)
		}
	}
	if _, _, err := (Oferta{"X", "A", 1, 1, "dz"}).PrecoUnitario(); err == nil {
		t.Error("unidade desconhecida deveria falhar")
	}
	if _, _, err := (Oferta{"X", "A", 1, 0, "kg"}).PrecoUnitario(); err == nil {
		t.Error("quantidade zero deveria falhar")
	}
}

func TestCompararDemoValores(t *testing.T) {
	grupos, err := Comparar(OfertasDemo())
	if err != nil {
		t.Fatal(err)
	}
	if len(grupos) != 6 {
		t.Fatalf("esperados 6 produtos, got %d", len(grupos))
	}
	porNome := map[string]GrupoProduto{}
	for _, g := range grupos {
		porNome[g.Produto] = g
	}
	arroz := porNome["Arroz branco"]
	if arroz.MelhorLoja != "Mercado Sol" {
		t.Errorf("arroz melhor loja %s", arroz.MelhorLoja)
	}
	perto(t, "arroz melhor", arroz.MelhorUnitario, 4.98, 0.001)
	perto(t, "arroz economia", arroz.EconomiaPct, 9.3, 0.05)
	cafe := porNome["Café torrado"]
	if cafe.MelhorLoja != "Atacadão Bairro" {
		t.Errorf("café melhor loja %s", cafe.MelhorLoja)
	}
	azeite := porNome["Azeite"]
	if azeite.MelhorLoja != "Mercado Lua" { // 750 ml sai mais barato por L
		t.Errorf("azeite melhor loja %s", azeite.MelhorLoja)
	}
	// Leite: o fardo de 6 L do Atacadão perde por litro para o litro avulso da Lua.
	if !porNome["Leite integral"].Armadilha {
		t.Error("leite deveria sinalizar armadilha da embalagem maior")
	}
	if porNome["Papel higiênico"].MelhorLoja != "Mercado Lua" {
		t.Error("papel: melhor deveria ser Mercado Lua")
	}
}

func TestCestaDemo(t *testing.T) {
	c, err := Cesta(OfertasDemo(), CestaDemo())
	if err != nil {
		t.Fatal(err)
	}
	// Atacadão não tem azeite -> incompleta; melhor completa é a Lua.
	for _, cl := range c.PorLoja {
		if cl.Loja == "Atacadão Bairro" && cl.Completa {
			t.Error("Atacadão deveria estar incompleta (sem azeite)")
		}
	}
	if c.MelhorLoja != "Mercado Lua" {
		t.Errorf("melhor loja única %s", c.MelhorLoja)
	}
	perto(t, "melhor total", c.MelhorTotal, 162.45, 0.02)
	perto(t, "mix total", c.MixTotal, 151.35, 0.02)
	if c.EconomiaMix <= 0 {
		t.Errorf("mix deveria economizar, got %v", c.EconomiaMix)
	}
	if _, err := Cesta(OfertasDemo(), []ItemCesta{{"Inexistente", 1}}); err == nil {
		t.Error("produto sem oferta deveria falhar")
	}
}

func TestLerCSV(t *testing.T) {
	ofertas, err := LerCSV("# comentário\nproduto;loja;preco;quantidade;unidade\nArroz;Sol;24,90;5;kg\nCafé;Lua;21.50;500;g\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(ofertas) != 2 || ofertas[0].Preco != 24.90 || ofertas[1].Preco != 21.50 {
		t.Errorf("CSV lido errado: %+v", ofertas)
	}
	if _, err := LerCSV("só;três;campos\n"); err == nil {
		t.Error("linha malformada deveria falhar")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Error("demo não determinística")
	}
	if graficoSVG() != graficoSVG() {
		t.Error("gráfico não determinístico")
	}
	if !strings.Contains(rodarDemo(), "Melhor loja única: Mercado Lua") {
		t.Error("demo sem melhor loja esperada")
	}
	if !strings.Contains(graficoSVG(), "<svg") {
		t.Error("gráfico sem svg")
	}
}
