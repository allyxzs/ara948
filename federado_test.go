package main

import (
	"math"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, obtido, esperado, tol float64) {
	t.Helper()
	if math.Abs(obtido-esperado) > tol {
		t.Errorf("%s = %v, esperado %v (±%v)", nome, obtido, esperado, tol)
	}
}

// FedAvg ponderado exato: lr=1 leva cada cliente ao alvo; a média
// ponderada por exemplos (1 e 3) de [2,0] e [0,4] é [0.5, 3].
func TestFedAvgPonderadoExato(t *testing.T) {
	r, err := Treinar(Entrada{
		Clientes: []Cliente{
			{Nome: "A", Exemplos: 1, Alvo: []float64{2, 0}},
			{Nome: "B", Exemplos: 3, Alvo: []float64{0, 4}},
		},
		Rodadas: 1, TaxaAprendizado: 1, PesosIniciais: []float64{0, 0}, LimiarRuido: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "pesos[0]", r.PesosFinais[0], 0.5, 1e-12)
	perto(t, "pesos[1]", r.PesosFinais[1], 3.0, 1e-12)
	if r.TotalExclusoes != 0 {
		t.Errorf("exclusões = %d, esperado 0", r.TotalExclusoes)
	}
}

// Sem ponderação (exemplos iguais), FedAvg é a média simples.
func TestFedAvgMediaSimples(t *testing.T) {
	r, err := Treinar(Entrada{
		Clientes: []Cliente{
			{Nome: "A", Exemplos: 100, Alvo: []float64{1, 3}},
			{Nome: "B", Exemplos: 100, Alvo: []float64{3, 5}},
		},
		Rodadas: 1, TaxaAprendizado: 1, LimiarRuido: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "pesos[0]", r.PesosFinais[0], 2, 1e-12)
	perto(t, "pesos[1]", r.PesosFinais[1], 4, 1e-12)
}

// O cliente ruidoso da demo é detectado e excluído em toda rodada, e
// os pesos finais ficam perto dos alvos honestos (não do ruído).
func TestDeteccaoDoRuidosoNaDemo(t *testing.T) {
	r, err := Treinar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Rodadas) != 8 {
		t.Fatalf("rodadas = %d", len(r.Rodadas))
	}
	for _, rodada := range r.Rodadas {
		if len(rodada.Excluidos) != 1 || rodada.Excluidos[0] != "Aparelho do Zangão" {
			t.Errorf("rodada %d excluiu %v", rodada.Numero, rodada.Excluidos)
		}
		if len(rodada.Aceitos) != 5 {
			t.Errorf("rodada %d aceitos = %v", rodada.Numero, rodada.Aceitos)
		}
	}
	if r.TotalExclusoes != 8 {
		t.Errorf("total_exclusoes = %d", r.TotalExclusoes)
	}
	// média ponderada dos alvos honestos ≈ [1.023, -0.523, 0.823, 0.173]
	esperado := []float64{1.023, -0.523, 0.823, 0.173}
	for j := range esperado {
		perto(t, "peso final", r.PesosFinais[j], esperado[j], 0.02)
	}
}

func TestPerdaCaiRodadaARodada(t *testing.T) {
	r, err := Treinar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if !(r.PerdaFinal < r.PerdaInicial) {
		t.Errorf("perda não caiu: %v → %v", r.PerdaInicial, r.PerdaFinal)
	}
	anterior := math.Inf(1)
	for _, rodada := range r.Rodadas {
		if rodada.PerdaMSE >= anterior {
			t.Errorf("rodada %d: perda %v não caiu (anterior %v)", rodada.Numero, rodada.PerdaMSE, anterior)
		}
		anterior = rodada.PerdaMSE
	}
	if r.PrecisaoBrinquedoPct <= 90 || r.PrecisaoBrinquedoPct >= 100 {
		t.Errorf("precisão de brinquedo fora do esperado: %v", r.PrecisaoBrinquedoPct)
	}
}

// Com limiar altíssimo ninguém é excluído e o ruído contamina os pesos:
// a detecção é o que protege a agregação.
func TestSemDeteccaoRuidoContamina(t *testing.T) {
	entrada := EntradaDemo()
	entrada.LimiarRuido = 1000
	r, err := Treinar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalExclusoes != 0 {
		t.Fatalf("exclusões = %d com limiar enorme", r.TotalExclusoes)
	}
	limpo, err := Treinar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if !(r.PerdaFinal > limpo.PerdaFinal) {
		t.Errorf("perda com ruído (%v) deveria ser maior que sem (%v)", r.PerdaFinal, limpo.PerdaFinal)
	}
}

func TestValidacoes(t *testing.T) {
	base := EntradaDemo()
	casos := []struct {
		nome   string
		mexer  func(*Entrada)
		trecho string
	}{
		{"um cliente só", func(e *Entrada) { e.Clientes = e.Clientes[:1] }, "pelo menos 2 clientes"},
		{"rodadas zero", func(e *Entrada) { e.Rodadas = 0 }, "rodadas"},
		{"rodadas demais", func(e *Entrada) { e.Rodadas = 101 }, "rodadas"},
		{"lr zero", func(e *Entrada) { e.TaxaAprendizado = 0 }, "taxa_aprendizado"},
		{"lr maior que 1", func(e *Entrada) { e.TaxaAprendizado = 1.5 }, "taxa_aprendizado"},
		{"limiar menor que 1", func(e *Entrada) { e.LimiarRuido = 0.5 }, "limiar_ruido"},
		{"exemplos zero", func(e *Entrada) { e.Clientes[0].Exemplos = 0 }, "exemplos inválidos"},
		{"nome duplicado", func(e *Entrada) { e.Clientes[1].Nome = e.Clientes[0].Nome }, "duplicado"},
		{"dimensão divergente", func(e *Entrada) { e.Clientes[1].Alvo = []float64{1, 2} }, "dimensão"},
		{"alvo vazio", func(e *Entrada) { e.Clientes[0].Alvo = nil }, "sem vetor alvo"},
		{"ruído negativo", func(e *Entrada) { e.Clientes[0].Ruido = -1 }, "ruido inválido"},
		{"pesos iniciais errados", func(e *Entrada) { e.PesosIniciais = []float64{0, 0} }, "pesos_iniciais"},
		{"alvo NaN", func(e *Entrada) { e.Clientes[0].Alvo[0] = math.NaN() }, "não finito"},
	}
	for _, caso := range casos {
		entrada := base
		entrada.Clientes = append([]Cliente{}, base.Clientes...)
		for i := range entrada.Clientes {
			entrada.Clientes[i].Alvo = append([]float64{}, base.Clientes[i].Alvo...)
		}
		entrada.PesosIniciais = append([]float64{}, base.PesosIniciais...)
		caso.mexer(&entrada)
		_, err := Treinar(entrada)
		if err == nil {
			t.Errorf("%s: esperava erro", caso.nome)
		} else if !strings.Contains(err.Error(), caso.trecho) {
			t.Errorf("%s: erro %q não menciona %q", caso.nome, err, caso.trecho)
		}
	}
}

func TestLimiarPadraoEPesosDoZero(t *testing.T) {
	entrada := EntradaDemo()
	entrada.LimiarRuido = 0 // padrão 3
	entrada.PesosIniciais = nil
	r, err := Treinar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalExclusoes != 8 {
		t.Errorf("com limiar padrão, exclusões = %d", r.TotalExclusoes)
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	a, err := Treinar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Treinar(EntradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if a.PerdaFinal != b.PerdaFinal || a.PesosFinais[0] != b.PesosFinais[0] {
		t.Error("demo não determinística")
	}
	g1, g2 := GraficoSVG(), GraficoSVG()
	if g1 != g2 {
		t.Error("gráfico não determinístico")
	}
	if !strings.Contains(g1, "<svg") || !strings.Contains(g1, "ARA 948") {
		t.Error("gráfico sem svg/título")
	}
	// a resposta não devolve os alvos dos clientes (só nomes/exemplos)
	if !strings.Contains(avisoSimulacao, "Simulação") || !strings.Contains(notaPrivacidade, "privacidade diferencial") {
		t.Error("rótulos de simulação/privacidade ausentes")
	}
}
