package main

// web.go — servidor local da mesa de prova (só 127.0.0.1).
// GET / UI · GET /api/health · GET /api/demo · GET /api/paleta
// POST /api/marca {nome, cor, harmonia} → identidade completa.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func responderJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	responderJSON(w, status, map[string]any{"erro": msg})
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			erroJSON(w, 404, "rota desconhecida")
			return
		}
		if r.Method != http.MethodGet {
			erroJSON(w, 405, "método não permitido")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, paginaHTML())
	})
	saude := func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, 200, map[string]any{
			"status": "ok", "agente": "ara804-design-de-marcas",
			"versao": versao, "porta": 8040,
		})
	}
	mux.HandleFunc("/api/health", saude)
	mux.HandleFunc("/api/saude", saude)
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, 405, "método não permitido")
			return
		}
		responderJSON(w, 200, identidadeDemo())
	})
	mux.HandleFunc("/api/paleta", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, 405, "método não permitido")
			return
		}
		base, err := ParseHex(r.URL.Query().Get("cor"))
		if err != nil {
			erroJSON(w, 400, err.Error())
			return
		}
		harmonia := r.URL.Query().Get("harmonia")
		if harmonia == "" {
			harmonia = "analoga"
		}
		paleta, err := Paleta(base, harmonia)
		if err != nil {
			erroJSON(w, 400, err.Error())
			return
		}
		responderJSON(w, 200, map[string]any{
			"cor_base": base.Hex(), "nome_da_cor": NomeCor(base),
			"harmonia": harmonia, "paleta": paleta,
		})
	})
	mux.HandleFunc("/api/marca", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			erroJSON(w, 405, "use POST com {nome, cor, harmonia}")
			return
		}
		var pedido struct {
			Nome     string `json:"nome"`
			Cor      string `json:"cor"`
			Harmonia string `json:"harmonia"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, 8192))
		if err := dec.Decode(&pedido); err != nil {
			erroJSON(w, 400, "JSON inválido: envie {nome, cor, harmonia}")
			return
		}
		if pedido.Cor == "" {
			pedido.Cor = demoCor
		}
		base, err := ParseHex(pedido.Cor)
		if err != nil {
			erroJSON(w, 400, err.Error())
			return
		}
		id, err := GerarIdentidade(pedido.Nome, base, pedido.Harmonia)
		if err != nil {
			erroJSON(w, 400, err.Error())
			return
		}
		responderJSON(w, 200, id)
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 804 · mesa de prova em http://%s (só local, Ctrl+C para sair)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
