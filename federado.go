package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Aprendizado Federado — núcleo determinístico, local e SIMULADO.
//
// A ideia real que ele ensina: em aprendizado federado, cada cliente
// (celular, hospital, banco) treina o modelo nos próprios dados, que
// NUNCA saem do aparelho; só os pesos atualizados viajam para o
// servidor, que os combina — aqui pela média ponderada FedAvg
// (McMahan et al., 2017), ponderada pelo número de exemplos de cada
// cliente.
//
// A simulação de brinquedo: não há dados nem rede neural. Cada cliente
// fictício tem um vetor "alvo" (o que o treino local dele perseguiria)
// e, a cada rodada, dá um passo w += lr·(alvo − w), mais um ruído
// determinístico opcional. O servidor detecta cliente ruidoso pela
// norma do delta comparada à mediana das normas e o exclui daquela
// rodada. A "perda" é o MSE médio até os alvos dos clientes aceitos e
// a "precisão" é um número de brinquedo derivado dela — rotulados.
//
// Limites honestos: pesos PODEM vazar informação sobre os dados
// (ataques de inversão de gradiente existem); sistemas reais somam
// agregação segura e privacidade diferencial, que NÃO estão aqui.
// Isto é um modelo didático para entender o fluxo, não um sistema de
// privacidade pronto para produção.

type Cliente struct {
	Nome string `json:"nome"`
	// Exemplos é quantos exemplos fictícios o cliente tem localmente;
	// pesa na média FedAvg. Os exemplos em si nunca existem aqui.
	Exemplos int `json:"exemplos"`
	// Alvo é o vetor de pesos que o treino local persegue (brinquedo).
	Alvo []float64 `json:"alvo"`
	// Ruido é a amplitude de um ruído determinístico somado ao treino
	// local (sinais alternados por dimensão). Zero = cliente honesto.
	Ruido float64 `json:"ruido"`
}

type Entrada struct {
	Clientes        []Cliente `json:"clientes"`
	Rodadas         int       `json:"rodadas"`
	TaxaAprendizado float64   `json:"taxa_aprendizado"`
	PesosIniciais   []float64 `json:"pesos_iniciais"`
	// LimiarRuido: cliente cuja norma do delta passa de
	// LimiarRuido × mediana das normas é excluído da rodada.
	// Zero usa o padrão 3.
	LimiarRuido float64 `json:"limiar_ruido"`
}

type ClienteResumo struct {
	Nome     string `json:"nome"`
	Exemplos int    `json:"exemplos"`
}

type DetalheCliente struct {
	Nome       string  `json:"nome"`
	NormaDelta float64 `json:"norma_delta"`
	Aceito     bool    `json:"aceito"`
	Motivo     string  `json:"motivo"`
}

type Rodada struct {
	Numero               int              `json:"numero"`
	Pesos                []float64        `json:"pesos"`
	PerdaMSE             float64          `json:"perda_mse"`
	PrecisaoBrinquedoPct float64          `json:"precisao_brinquedo_pct"`
	Aceitos              []string         `json:"aceitos"`
	Excluidos            []string         `json:"excluidos"`
	ExemplosAceitos      int              `json:"exemplos_aceitos"`
	MedianaNormas        float64          `json:"mediana_normas"`
	Detalhes             []DetalheCliente `json:"detalhes"`
}

type Resultado struct {
	Clientes             []ClienteResumo `json:"clientes"`
	Dimensao             int             `json:"dimensao"`
	PesosIniciais        []float64       `json:"pesos_iniciais"`
	PesosFinais          []float64       `json:"pesos_finais"`
	PerdaInicial         float64         `json:"perda_inicial"`
	PerdaFinal           float64         `json:"perda_final"`
	PrecisaoBrinquedoPct float64         `json:"precisao_brinquedo_pct"`
	Rodadas              []Rodada        `json:"rodadas"`
	TotalExclusoes       int             `json:"total_exclusoes"`
	Aviso                string          `json:"aviso"`
	Privacidade          string          `json:"privacidade"`
}

const avisoSimulacao = "Simulação local rotulada: clientes fictícios, sem dados reais, sem rede neural e sem rede — os dados nunca saem do cliente porque nem existem; só pesos de brinquedo circulam nesta máquina."

const notaPrivacidade = "No aprendizado federado real, os dados ficam no aparelho e só os pesos viajam; mesmo assim pesos podem vazar informação (inversão de gradiente), por isso sistemas reais somam agregação segura e privacidade diferencial — nada disso está implementado aqui."

func finito(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

func validar(entrada Entrada) (dim int, limiar float64, err error) {
	if len(entrada.Clientes) < 2 {
		return 0, 0, fmt.Errorf("aprendizado federado precisa de pelo menos 2 clientes (vieram %d)", len(entrada.Clientes))
	}
	if len(entrada.Clientes) > 200 {
		return 0, 0, fmt.Errorf("clientes demais: %d (máximo 200)", len(entrada.Clientes))
	}
	if entrada.Rodadas < 1 || entrada.Rodadas > 100 {
		return 0, 0, fmt.Errorf("rodadas deve estar entre 1 e 100 (veio %d)", entrada.Rodadas)
	}
	if !finito(entrada.TaxaAprendizado) || entrada.TaxaAprendizado <= 0 || entrada.TaxaAprendizado > 1 {
		return 0, 0, fmt.Errorf("taxa_aprendizado deve estar em (0, 1] (veio %v)", entrada.TaxaAprendizado)
	}
	limiar = entrada.LimiarRuido
	if limiar == 0 {
		limiar = 3
	}
	if !finito(limiar) || limiar < 1 {
		return 0, 0, fmt.Errorf("limiar_ruido deve ser >= 1 (0 usa o padrão 3; veio %v)", entrada.LimiarRuido)
	}
	nomes := map[string]bool{}
	for _, c := range entrada.Clientes {
		if strings.TrimSpace(c.Nome) == "" {
			return 0, 0, fmt.Errorf("cliente sem nome")
		}
		if nomes[c.Nome] {
			return 0, 0, fmt.Errorf("cliente duplicado: %s", c.Nome)
		}
		nomes[c.Nome] = true
		if c.Exemplos <= 0 || c.Exemplos > 1000000 {
			return 0, 0, fmt.Errorf("cliente %s com exemplos inválidos: %d (deve ser 1..1000000)", c.Nome, c.Exemplos)
		}
		if len(c.Alvo) == 0 {
			return 0, 0, fmt.Errorf("cliente %s sem vetor alvo", c.Nome)
		}
		if dim == 0 {
			dim = len(c.Alvo)
			if dim > 32 {
				return 0, 0, fmt.Errorf("dimensão do vetor alvo grande demais: %d (máximo 32)", dim)
			}
		} else if len(c.Alvo) != dim {
			return 0, 0, fmt.Errorf("cliente %s com alvo de dimensão %d, esperado %d (todos os clientes treinam o mesmo modelo)", c.Nome, len(c.Alvo), dim)
		}
		for j, v := range c.Alvo {
			if !finito(v) {
				return 0, 0, fmt.Errorf("cliente %s com alvo[%d] não finito", c.Nome, j)
			}
		}
		if !finito(c.Ruido) || c.Ruido < 0 {
			return 0, 0, fmt.Errorf("cliente %s com ruido inválido: %v (deve ser >= 0)", c.Nome, c.Ruido)
		}
	}
	if len(entrada.PesosIniciais) != 0 && len(entrada.PesosIniciais) != dim {
		return 0, 0, fmt.Errorf("pesos_iniciais com dimensão %d, esperado %d (ou vazio para começar do zero)", len(entrada.PesosIniciais), dim)
	}
	for j, v := range entrada.PesosIniciais {
		if !finito(v) {
			return 0, 0, fmt.Errorf("pesos_iniciais[%d] não finito", j)
		}
	}
	return dim, limiar, nil
}

func mediana(valores []float64) float64 {
	ordenados := append([]float64{}, valores...)
	sort.Float64s(ordenados)
	n := len(ordenados)
	if n%2 == 1 {
		return ordenados[n/2]
	}
	return (ordenados[n/2-1] + ordenados[n/2]) / 2
}

func norma(v []float64) float64 {
	soma := 0.0
	for _, x := range v {
		soma += x * x
	}
	return math.Sqrt(soma)
}

// perdaMSE é a média, ponderada por exemplos, do MSE entre os pesos e o
// alvo de cada cliente da lista (média sobre as dimensões).
func perdaMSE(pesos []float64, clientes []Cliente) float64 {
	totalExemplos := 0
	soma := 0.0
	for _, c := range clientes {
		mse := 0.0
		for j := range pesos {
			d := pesos[j] - c.Alvo[j]
			mse += d * d
		}
		mse /= float64(len(pesos))
		soma += float64(c.Exemplos) * mse
		totalExemplos += c.Exemplos
	}
	if totalExemplos == 0 {
		return 0
	}
	return soma / float64(totalExemplos)
}

// precisaoBrinquedo converte a perda num percentual didático. NÃO é
// acurácia de verdade: nenhum exemplo é classificado.
func precisaoBrinquedo(perda float64) float64 {
	return 100 / (1 + perda)
}

// Treinar roda as rodadas federadas simuladas: treino local por cliente,
// detecção de ruidoso pela norma do delta vs. mediana, e agregação
// FedAvg ponderada por exemplos entre os aceitos.
func Treinar(entrada Entrada) (Resultado, error) {
	dim, limiar, err := validar(entrada)
	if err != nil {
		return Resultado{}, err
	}
	pesos := make([]float64, dim)
	copy(pesos, entrada.PesosIniciais)
	iniciais := append([]float64{}, pesos...)

	resumo := make([]ClienteResumo, len(entrada.Clientes))
	for i, c := range entrada.Clientes {
		resumo[i] = ClienteResumo{Nome: c.Nome, Exemplos: c.Exemplos}
	}
	resultado := Resultado{
		Clientes:      resumo,
		Dimensao:      dim,
		PesosIniciais: iniciais,
		PerdaInicial:  perdaMSE(pesos, entrada.Clientes),
		Aviso:         avisoSimulacao,
		Privacidade:   notaPrivacidade,
	}

	for numero := 1; numero <= entrada.Rodadas; numero++ {
		// 1) Treino local: cada cliente parte dos pesos globais e dá
		//    um passo em direção ao próprio alvo (+ ruído, se houver).
		//    Só o vetor resultante "viaja" — o alvo/dados ficam locais.
		locais := make([][]float64, len(entrada.Clientes))
		normas := make([]float64, len(entrada.Clientes))
		for i, c := range entrada.Clientes {
			local := make([]float64, dim)
			delta := make([]float64, dim)
			for j := 0; j < dim; j++ {
				ruido := 0.0
				if c.Ruido > 0 {
					sinal := 1.0
					if (i+j)%2 == 1 {
						sinal = -1
					}
					ruido = sinal * c.Ruido
				}
				local[j] = pesos[j] + entrada.TaxaAprendizado*(c.Alvo[j]-pesos[j]) + ruido
				delta[j] = local[j] - pesos[j]
			}
			locais[i] = local
			normas[i] = norma(delta)
		}

		// 2) Detecção de ruidoso: norma do delta muito acima da mediana
		//    do grupo indica atualização anômala; o cliente sai desta
		//    rodada (documentado no detalhe), mas volta na próxima.
		med := mediana(normas)
		rodada := Rodada{Numero: numero, MedianaNormas: med}
		var aceitos []Cliente
		for i, c := range entrada.Clientes {
			detalhe := DetalheCliente{Nome: c.Nome, NormaDelta: normas[i], Aceito: true,
				Motivo: "atualização dentro do padrão do grupo"}
			if normas[i] > limiar*med && normas[i] > 0 {
				detalhe.Aceito = false
				detalhe.Motivo = fmt.Sprintf("norma do delta %.3f > %.1f × mediana %.3f — excluído desta rodada", normas[i], limiar, med)
				rodada.Excluidos = append(rodada.Excluidos, c.Nome)
				resultado.TotalExclusoes++
			} else {
				rodada.Aceitos = append(rodada.Aceitos, c.Nome)
				rodada.ExemplosAceitos += c.Exemplos
				aceitos = append(aceitos, c)
			}
			rodada.Detalhes = append(rodada.Detalhes, detalhe)
		}
		if rodada.Excluidos == nil {
			rodada.Excluidos = []string{}
		}
		if len(aceitos) == 0 {
			// Não deveria acontecer com limiar >= 1 (quem está na
			// mediana nunca passa do limiar), mas nunca agregue vazio.
			return Resultado{}, fmt.Errorf("rodada %d sem clientes aceitos", numero)
		}

		// 3) FedAvg: média dos pesos locais ponderada por exemplos.
		novos := make([]float64, dim)
		for i, c := range entrada.Clientes {
			if !rodada.Detalhes[i].Aceito {
				continue
			}
			for j := 0; j < dim; j++ {
				novos[j] += float64(c.Exemplos) * locais[i][j]
			}
		}
		for j := range novos {
			novos[j] /= float64(rodada.ExemplosAceitos)
		}
		pesos = novos

		rodada.Pesos = append([]float64{}, pesos...)
		rodada.PerdaMSE = perdaMSE(pesos, aceitos)
		rodada.PrecisaoBrinquedoPct = precisaoBrinquedo(rodada.PerdaMSE)
		resultado.Rodadas = append(resultado.Rodadas, rodada)
	}

	resultado.PesosFinais = append([]float64{}, pesos...)
	ultima := resultado.Rodadas[len(resultado.Rodadas)-1]
	resultado.PerdaFinal = ultima.PerdaMSE
	resultado.PrecisaoBrinquedoPct = ultima.PrecisaoBrinquedoPct
	return resultado, nil
}
