package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 948 — Aprendizado Federado (colmeia)
Modelos treinados sem centralizar dados pessoais: cada cliente fictício
treina local, só os pesos viajam e a rainha agrega por FedAvg ponderado.
Simulação local rotulada — sem dados reais, sem rede, nada sai da máquina.

Uso:
  ./bin/ara948 demo                    colmeia fictícia (6 clientes, 1 ruidoso)
  ./bin/ara948 treinar arquivo.json    roda as rodadas federadas do arquivo
  ./bin/ara948 grafico [arquivo]       curva de perda SVG da demo (padrão: stdout)
  ./bin/ara948 serve [--porta N]       colmeia web em 127.0.0.1:9480
  ./bin/ara948 --version               versão
  ./bin/ara948 --help                  esta ajuda

Formato da entrada (veja exemplo/colmeia.json):
  {"clientes":[{"nome":"Celular da Ana","exemplos":1200,
                "alvo":[1.0,-0.5,0.8,0.2],"ruido":0}],
   "rodadas":8,"taxa_aprendizado":0.5,
   "pesos_iniciais":[0,0,0,0],"limiar_ruido":3}
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara948", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "treinar":
		if len(args) < 2 {
			return fmt.Errorf("uso: treinar arquivo.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada Entrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		resultado, err := Treinar(entrada)
		if err != nil {
			return err
		}
		imprimirResultado(resultado)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}
