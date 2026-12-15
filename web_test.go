package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func chamar(t *testing.T, metodo, caminho, corpo string) (int, map[string]any, string) {
	t.Helper()
	var req *http.Request
	if corpo != "" {
		req = httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(metodo, caminho, nil)
	}
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	texto := rec.Body.String()
	var dados map[string]any
	json.Unmarshal([]byte(texto), &dados)
	return rec.Code, dados, texto
}

func TestServidorSaudeEDemo(t *testing.T) {
	status, dados, _ := chamar(t, "GET", "/api/health", "")
	if status != 200 || dados["status"] != "ok" || dados["porta"] != float64(8040) {
		t.Fatalf("health: %d %v", status, dados)
	}
	status, dados, _ = chamar(t, "GET", "/api/demo", "")
	if status != 200 || dados["nome"] != "Café Aurora" || dados["iniciais"] != "CA" {
		t.Fatalf("demo: %d %v", status, dados["nome"])
	}
	if paleta, ok := dados["paleta"].([]any); !ok || len(paleta) != 5 {
		t.Fatalf("demo sem 5 amostras: %v", dados["paleta"])
	}
}

func TestServidorPaginaSemCDN(t *testing.T) {
	status, _, html := chamar(t, "GET", "/", "")
	if status != 200 {
		t.Fatalf("GET / = %d", status)
	}
	for _, trecho := range []string{"mesa de prova", "leque", "CARIMBAR IDENTIDADE", "BLOCO DE PEDIDOS"} {
		if !strings.Contains(html, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(html, "http://") || strings.Contains(html, "https://") {
		t.Fatal("página referencia rede externa (CDN)")
	}
}

func TestServidorMarcaEPaleta(t *testing.T) {
	status, dados, _ := chamar(t, "POST", "/api/marca",
		`{"nome":"Padaria do Zé","cor":"#1D6F5F","harmonia":"triadica"}`)
	if status != 200 || dados["iniciais"] != "PZ" || dados["harmonia"] != "triadica" {
		t.Fatalf("marca: %d %v", status, dados)
	}
	if mono, _ := dados["monograma_svg"].(string); !strings.Contains(mono, ">PZ</text>") {
		t.Fatal("monograma da API sem iniciais PZ")
	}
	status, dados, _ = chamar(t, "GET", "/api/paleta?cor=%23C7512C&harmonia=complementar", "")
	if status != 200 {
		t.Fatalf("paleta: %d %v", status, dados)
	}
	if paleta, _ := dados["paleta"].([]any); len(paleta) != 5 {
		t.Fatalf("paleta com %d amostras", len(paleta))
	}
}

func TestServidorErros(t *testing.T) {
	casos := []struct {
		metodo, caminho, corpo string
		esperado               int
	}{
		{"POST", "/api/marca", `{"nome":"","cor":"#C7512C"}`, 400},
		{"POST", "/api/marca", `{"nome":"X","cor":"roxo"}`, 400},
		{"POST", "/api/marca", `{quebrado`, 400},
		{"GET", "/api/marca", "", 405},
		{"GET", "/api/paleta?cor=zzz", "", 400},
		{"GET", "/nada", "", 404},
	}
	for _, c := range casos {
		if status, _, _ := chamar(t, c.metodo, c.caminho, c.corpo); status != c.esperado {
			t.Fatalf("%s %s = %d, esperado %d", c.metodo, c.caminho, status, c.esperado)
		}
	}
}
