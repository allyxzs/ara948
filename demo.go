package main

import (
	"fmt"
	"strings"
)

// EntradaDemo é a colmeia fictícia da demonstração: 6 aparelhos que
// treinam sem compartilhar dados, um deles ruidoso (o zangão).
// Valores e data de referência fixos — mesma saída em qualquer máquina.
func EntradaDemo() Entrada {
	return Entrada{
		Clientes: []Cliente{
			{Nome: "Celular da Ana", Exemplos: 1200, Alvo: []float64{1.00, -0.50, 0.80, 0.20}},
			{Nome: "Celular do Bruno", Exemplos: 800, Alvo: []float64{0.90, -0.40, 0.70, 0.30}},
			{Nome: "Tablet da Clara", Exemplos: 2000, Alvo: []float64{1.10, -0.60, 0.90, 0.10}},
			{Nome: "Notebook do Diego", Exemplos: 500, Alvo: []float64{0.95, -0.45, 0.75, 0.25}},
			{Nome: "Celular da Elisa", Exemplos: 1500, Alvo: []float64{1.05, -0.55, 0.85, 0.15}},
			{Nome: "Aparelho do Zangão", Exemplos: 900, Alvo: []float64{1.00, -0.50, 0.80, 0.20}, Ruido: 2.5},
		},
		Rodadas:         8,
		TaxaAprendizado: 0.5,
		PesosIniciais:   []float64{0, 0, 0, 0},
		LimiarRuido:     3,
	}
}

func formatarPesos(pesos []float64) string {
	partes := make([]string, len(pesos))
	for i, p := range pesos {
		partes[i] = fmt.Sprintf("%.4f", p)
	}
	return "[" + strings.Join(partes, ", ") + "]"
}

func imprimirResultado(r Resultado) {
	fmt.Println("ARA 948 — Aprendizado Federado (colmeia)")
	fmt.Println(avisoSimulacao)
	fmt.Println("data_referencia: 2026-12-16 · clientes fictícios, nenhum dado pessoal envolvido")
	fmt.Println()
	fmt.Printf("clientes: %d · dimensão do modelo: %d · pesos iniciais: %s\n",
		len(r.Clientes), r.Dimensao, formatarPesos(r.PesosIniciais))
	fmt.Printf("perda_inicial_mse: %.6f (sobre todos os clientes, antes de treinar)\n", r.PerdaInicial)
	fmt.Println()
	for _, rodada := range r.Rodadas {
		excluidos := "nenhum"
		if len(rodada.Excluidos) > 0 {
			excluidos = strings.Join(rodada.Excluidos, ", ")
		}
		fmt.Printf("rodada %d: perda_mse=%.6f precisao_brinquedo_pct=%.2f aceitos=%d excluidos=%s\n",
			rodada.Numero, rodada.PerdaMSE, rodada.PrecisaoBrinquedoPct,
			len(rodada.Aceitos), excluidos)
	}
	fmt.Println()
	ultima := r.Rodadas[len(r.Rodadas)-1]
	for _, d := range ultima.Detalhes {
		estado := "aceito"
		if !d.Aceito {
			estado = "EXCLUÍDO (ruidoso detectado)"
		}
		fmt.Printf("cliente %-20s norma_delta=%.4f %s\n", d.Nome, d.NormaDelta, estado)
	}
	fmt.Println()
	fmt.Printf("pesos_finais: %s\n", formatarPesos(r.PesosFinais))
	fmt.Printf("perda_final_mse: %.6f · precisao_brinquedo_pct: %.2f (número didático, não é acurácia real)\n",
		r.PerdaFinal, r.PrecisaoBrinquedoPct)
	fmt.Printf("total_exclusoes: %d (o ruidoso sai de cada rodada em que aparece)\n", r.TotalExclusoes)
	fmt.Println("privacidade: " + notaPrivacidade)
}

func rodarDemo() error {
	r, err := Treinar(EntradaDemo())
	if err != nil {
		return err
	}
	imprimirResultado(r)
	return nil
}
