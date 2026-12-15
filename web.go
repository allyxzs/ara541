package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type pedidoComparar struct {
	Ofertas []Oferta    `json:"ofertas"`
	Cesta   []ItemCesta `json:"cesta"`
}

type respostaComparar struct {
	Ofertas []Oferta        `json:"ofertas"`
	Grupos  []GrupoProduto  `json:"grupos"`
	Cesta   *ResultadoCesta `json:"cesta,omitempty"`
}

func montarResposta(ofertas []Oferta, cesta []ItemCesta) (respostaComparar, error) {
	grupos, err := Comparar(ofertas)
	if err != nil {
		return respostaComparar{}, err
	}
	resp := respostaComparar{Ofertas: ofertas, Grupos: grupos}
	if len(cesta) > 0 {
		c, err := Cesta(ofertas, cesta)
		if err != nil {
			return respostaComparar{}, err
		}
		resp.Cesta = &c
	}
	return resp, nil
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara541", "versao": versao, "porta": 5410})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		resp, err := montarResposta(OfertasDemo(), CestaDemo())
		if err != nil {
			escreverJSON(w, http.StatusInternalServerError, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, resp)
	})
	mux.HandleFunc("POST /api/comparar", func(w http.ResponseWriter, r *http.Request) {
		var pedido pedidoComparar
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := dec.Decode(&pedido); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		resp, err := montarResposta(pedido.Ofertas, pedido.Cesta)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, resp)
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 541 Compras Inteligentes em http://%s (só local)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
