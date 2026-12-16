package main

import (
	"fmt"
	"math"
	"strings"
)

// GraficoSVG desenha a curva de perda da demo sobre favos de cera:
// perda MSE por rodada caindo, com marcadores hexagonais. Determinístico.
func GraficoSVG() string {
	r, err := Treinar(EntradaDemo())
	if err != nil {
		panic(err)
	}
	const largura, altura = 820, 460
	const margemEsq, margemDir, topo, base = 84, 36, 84, 384
	// Escala logarítmica: a perda cai ordens de grandeza entre rodadas.
	maxLog := math.Log10(r.PerdaInicial)
	minLog := math.Log10(math.Max(r.PerdaFinal, 1e-9))
	if maxLog-minLog < 0.5 {
		minLog = maxLog - 0.5
	}
	xDe := func(i int) float64 {
		// i = 0 é o início; i = len(rodadas) é a última rodada.
		return margemEsq + float64(i)/float64(len(r.Rodadas))*(largura-margemEsq-margemDir)
	}
	yDe := func(perda float64) float64 {
		l := math.Log10(math.Max(perda, 1e-9))
		return topo + (maxLog-l)/(maxLog-minLog)*(base-topo)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#3a2a12"/>` + "\n")
	// favos de fundo
	for linha := 0; linha < 7; linha++ {
		for coluna := 0; coluna < 13; coluna++ {
			cx := 40 + coluna*64 + (linha%2)*32
			cy := 40 + linha*62
			fmt.Fprintf(&b, `<polygon points="%s" fill="none" stroke="#5a431c" stroke-width="2"/>`+"\n", hexagono(float64(cx), float64(cy), 30))
		}
	}
	fmt.Fprintf(&b, `<text x="32" y="40" font-family="Georgia,serif" font-size="23" fill="#f7e3ac">ARA 948 · A perda caindo rodada a rodada</text>`+"\n")
	fmt.Fprintf(&b, `<text x="32" y="62" font-family="monospace" font-size="12" fill="#d9b96a">FedAvg ponderado · 6 clientes fictícios · 1 ruidoso excluído · escala log</text>`+"\n")
	// grade horizontal com rótulos de perda
	for k := 0; k <= 4; k++ {
		l := minLog + (maxLog-minLog)*float64(k)/4
		y := topo + (maxLog-l)/(maxLog-minLog)*(base-topo)
		fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#6b5322" stroke-width="1"/>`+"\n", margemEsq, y, largura-margemDir, y)
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" font-family="monospace" font-size="11" fill="#d9b96a" text-anchor="end">%.4f</text>`+"\n", margemEsq-8, y+4, math.Pow(10, l))
	}
	// curva: início + cada rodada
	pontos := []string{fmt.Sprintf("%.1f,%.1f", xDe(0), yDe(r.PerdaInicial))}
	for i, rodada := range r.Rodadas {
		pontos = append(pontos, fmt.Sprintf("%.1f,%.1f", xDe(i+1), yDe(rodada.PerdaMSE)))
	}
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#f2b33d" stroke-width="3.5" stroke-linejoin="round"/>`+"\n", strings.Join(pontos, " "))
	fmt.Fprintf(&b, `<polygon points="%s" fill="#f7e3ac" stroke="#8a5a12" stroke-width="2"/>`+"\n", hexagono(xDe(0), yDe(r.PerdaInicial), 9))
	for i, rodada := range r.Rodadas {
		fmt.Fprintf(&b, `<polygon points="%s" fill="#f2b33d" stroke="#5a3c08" stroke-width="2"/>`+"\n", hexagono(xDe(i+1), yDe(rodada.PerdaMSE), 9))
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="11" fill="#d9b96a" text-anchor="middle">%d</text>`+"\n", xDe(i+1), base+22, rodada.Numero)
	}
	fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="11" fill="#d9b96a" text-anchor="middle">início</text>`+"\n", xDe(0), base+22)
	fmt.Fprintf(&b, `<text x="32" y="%d" font-family="monospace" font-size="12" fill="#f7e3ac">perda MSE %.6f → %.6f · precisão de brinquedo %.2f%% (didática, não é acurácia)</text>`+"\n",
		altura-34, r.PerdaInicial, r.PerdaFinal, r.PrecisaoBrinquedoPct)
	fmt.Fprintf(&b, `<text x="32" y="%d" font-family="monospace" font-size="11" fill="#b98f3e">eixo x = rodada federada · simulação local, dados nunca saem do cliente</text>`+"\n", altura-14)
	b.WriteString("</svg>\n")
	return b.String()
}

func hexagono(cx, cy, raio float64) string {
	partes := make([]string, 6)
	for i := 0; i < 6; i++ {
		angulo := math.Pi/3*float64(i) + math.Pi/6
		partes[i] = fmt.Sprintf("%.1f,%.1f", cx+raio*math.Cos(angulo), cy+raio*math.Sin(angulo))
	}
	return strings.Join(partes, " ")
}
