# ARA 541 · Compras Inteligentes

![Demonstração do ARA 541](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 541: etiqueta de oferta amarela">

**A etiqueta grande mente; o preço por kg / L / unidade, não.**

Agente de domínio da família ARA para comparar preços de mercado do jeito
certo: você anota as etiquetas que viu (loja, preço, tamanho da embalagem)
e o 541 normaliza tudo para **R$ por kg, por litro ou por unidade**,
monta o ranking por produto, denuncia a armadilha do pacote "econômico"
que sai mais caro por kg e calcula quanto custa a sua cesta em cada loja —
e no mix item a item. Tudo **local e privado**: Go só com a biblioteca
padrão, sem nuvem, sem conta, sem dependência externa.

> Honestidade: nenhum preço é buscado ao vivo e não há IA aqui. Os preços
> são os que **você** informa; a demo usa preços fictícios fixos.

## O que ele faz

- **Normaliza unidades** — `g`/`kg`, `ml`/`L` e `un` viram preço por
  kg/L/unidade, comparável entre embalagens de tamanhos diferentes.
- **Ranking por produto** — melhor loja, pior preço, economia % e o
  quanto cada oferta está acima da melhor.
- **Armadilha da embalagem maior** — quando o pacote grande sai mais caro
  por unidade que o pequeno, ele avisa (na demo: o fardo de 6 L de leite
  a R$ 4,98/L perde para o litro avulso de R$ 4,79/L).
- **Cesta da semana** — custo total por loja (marcando lojas incompletas),
  melhor loja única e o mix ótimo item a item, com a economia de fazer
  uma segunda parada.
- **Etiqueta de prateleira web** — a interface é uma etiqueta de oferta
  ampliada, com o preço unitário gigante e a letra miúda virando
  protagonista; dá para colar novas etiquetas pelo formulário.

## Exemplo real (demo determinística)

```text
$ ./bin/ara541 demo
Arroz branco — melhor: Mercado Sol a R$ 4,98/kg (economia de 9,3% vs pior)
Azeite — melhor: Mercado Lua a R$ 59,87/L (economia de 25,0% vs pior)
Café torrado — melhor: Atacadão Bairro a R$ 33,90/kg (economia de 21,2% vs pior)
...
Cesta da semana (5 kg arroz, 2 kg feijão, 6 L leite, 1 kg café, 0,5 L azeite, 12 un papel):
  Mercado Lua      R$ 162,45 (completa)
  Mercado Sol      R$ 175,22 (completa)
  Atacadão Bairro  R$ 137,43 (faltando: Azeite)
Melhor loja única: Mercado Lua — R$ 162,45
Mix item a item (Atacadão Bairro + Mercado Lua + Mercado Sol): R$ 151,35
```

![Etiqueta de prateleira do ARA 541](assets/print.png)

![Gráfico melhor × pior por produto](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```bash
./bin/ara541 demo                        # comparação fictícia determinística
./bin/ara541 comparar exemplo/ofertas.csv
./bin/ara541 serve                       # http://127.0.0.1:5410 (só local)
./bin/ara541 grafico assets/grafico.svg  # regenera o gráfico
./bin/ara541 --help
```

Suas etiquetas vão num CSV simples (`produto;loja;preco;quantidade;unidade`,
vírgula decimal aceita) — veja [`exemplo/ofertas.csv`](exemplo/ofertas.csv):

```csv
Arroz branco;Mercado Sol;24,90;5;kg
Café torrado;Mercado Sol;18,90;500;g
```

## Interface web e API JSON

`./bin/ara541 serve` sobe a etiqueta em **http://127.0.0.1:5410**
(somente localhost). Endpoints:

- `GET /` — etiqueta de prateleira interativa
- `GET /api/health` — `{"ok":true,"agente":"ara541","versao":"1.0.0","porta":5410}`
- `GET /api/demo` — grupos comparados + cesta da demo
- `POST /api/comparar` — `{"ofertas":[...],"cesta":[...]}` devolve ranking e cesta

## Testes

```bash
make test    # go vet + go test
make check   # testes + gráfico byte a byte + demo + exemplo
```

Os testes cobrem conversão de unidades, valores exatos da demo
(melhor loja única Mercado Lua, R$ 162,45; mix R$ 151,35), leitura de CSV
e os endpoints HTTP.

## Privacidade

Nada sai da máquina: sem rede externa, sem telemetria, sem cadastro.
Seus preços e sua lista ficam onde você os colocou.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
