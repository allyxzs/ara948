package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health = %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara948" || corpo["porta"] != float64(9480) {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Colmeia Federada") {
		t.Errorf("página = %d", rec.Code)
	}
	for _, trecho := range []string{"clip-path", "abelha", "ZANGÃO EXPULSO", "Simulação local rotulada", "/api/treinar"} {
		if !strings.Contains(rec.Body.String(), trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Clientes) != 6 || r.TotalExclusoes != 8 || !(r.PerdaFinal < r.PerdaInicial) {
		t.Errorf("demo inesperada: clientes=%d exclusões=%d perda %v→%v",
			len(r.Clientes), r.TotalExclusoes, r.PerdaInicial, r.PerdaFinal)
	}
	// os alvos dos clientes não vazam na resposta
	if strings.Contains(rec.Body.String(), "\"alvo\"") {
		t.Error("resposta da API expõe o alvo dos clientes")
	}
}

func TestTreinarViaAPI(t *testing.T) {
	corpo := `{"clientes":[
		{"nome":"A","exemplos":1,"alvo":[2,0],"ruido":0},
		{"nome":"B","exemplos":3,"alvo":[0,4],"ruido":0}],
		"rodadas":1,"taxa_aprendizado":1,"pesos_iniciais":[0,0],"limiar_ruido":10}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/treinar", strings.NewReader(corpo))
	novoHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("treinar = %d: %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.PesosFinais[0] != 0.5 || r.PesosFinais[1] != 3 {
		t.Errorf("FedAvg via API = %v, esperado [0.5 3]", r.PesosFinais)
	}
}

func TestErrosDaAPI(t *testing.T) {
	casos := []struct {
		metodo, rota, corpo string
		esperado            int
	}{
		{http.MethodPost, "/api/treinar", `{"clientes":[],"rodadas":1,"taxa_aprendizado":0.5}`, http.StatusBadRequest},
		{http.MethodPost, "/api/treinar", `{json quebrado`, http.StatusBadRequest},
		{http.MethodGet, "/api/treinar", "", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/health", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/nada", "", http.StatusNotFound},
	}
	for _, caso := range casos {
		rec := httptest.NewRecorder()
		var corpo *strings.Reader
		if caso.corpo != "" {
			corpo = strings.NewReader(caso.corpo)
		} else {
			corpo = strings.NewReader("")
		}
		novoHandler().ServeHTTP(rec, httptest.NewRequest(caso.metodo, caso.rota, corpo))
		if rec.Code != caso.esperado {
			t.Errorf("%s %s = %d, esperado %d", caso.metodo, caso.rota, rec.Code, caso.esperado)
		}
	}
}
