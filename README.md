<p align="center">
  <img src="assets/demo.gif" width="820" alt="Colmeia federada: abelhas voam dos favos dos clientes até a rainha, a perda cai rodada a rodada e o zangão ruidoso fica marcado como expulso">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Abelha sobre a rainha hexagonal, cercada de favos">
</p>

<h1 align="center">ARA 948 — Aprendizado Federado</h1>

<p align="center"><em>Cada abelha treina no seu favo; só o mel — os pesos — chega à rainha.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Colmeia com a rainha FedAvg no centro, um favo hexagonal por cliente, o zangão expulso e a curva de perda caindo">
</p>

O **Aprendizado Federado** mostra, numa colmeia, como treinar um modelo
**sem centralizar dados pessoais**: cada cliente fictício (celular,
tablet, notebook) treina **localmente**, só os **pesos atualizados**
viajam para o servidor — a rainha —, que os combina pela média
ponderada **FedAvg** (ponderada pelo número de exemplos de cada
cliente). Um cliente **ruidoso** (o zangão) é detectado pela norma da
atualização e **excluído de cada rodada**. Tudo **100% na sua
máquina**, em Go só com a biblioteca padrão: sem rede, sem nuvem, sem
conta, sem telemetria.

> **Honestidade científica:** é uma **simulação local rotulada**.
> Não há dados reais, rede neural nem rede: cada cliente de brinquedo
> tem um vetor "alvo" e dá um passo `w += lr·(alvo − w)` por rodada
> (mais ruído determinístico, se houver). A "perda" é o MSE médio até
> os alvos dos clientes aceitos e a "precisão" é um **número didático**
> derivado dela — não é acurácia de verdade. Serve para entender o
> fluxo federado, não para treinar modelo nenhum.

É o agente **948** da família ARA (9xx — Inteligência & Pesquisa).

## A demonstração

`./bin/ara948 demo` solta 6 clientes fictícios por 8 rodadas
(taxa de aprendizado 0,5, limiar de ruído 3× a mediana), sempre com os
mesmos valores, em qualquer máquina ou clone. Saída real conferida:

| Rodada | Perda MSE | Precisão de brinquedo | Aceitos | Excluído |
|---|---|---|---|---|
| 1 | 0,132960 | 88,26% | 5 | Aparelho do Zangão |
| 2 | 0,036763 | 96,45% | 5 | Aparelho do Zangão |
| 3 | 0,012714 | 98,74% | 5 | Aparelho do Zangão |
| 4 | 0,006701 | 99,33% | 5 | Aparelho do Zangão |
| 5 | 0,005198 | 99,48% | 5 | Aparelho do Zangão |
| 6 | 0,004822 | 99,52% | 5 | Aparelho do Zangão |
| 7 | 0,004729 | 99,53% | 5 | Aparelho do Zangão |
| 8 | 0,004705 | 99,53% | 5 | Aparelho do Zangão |

- Perda inicial (antes de treinar, sobre todos): **0,513152**.
- Pesos finais: **[1.0243, -0.5263, 0.8251, 0.1710]** — perto da média
  ponderada dos alvos honestos, sem a contaminação do zangão.
- Na última rodada, a norma do delta do zangão é **5,0240**, contra
  0,0243–0,1241 dos clientes honestos: é esse salto que a detecção pega.
- Total de exclusões: **8** (o ruidoso sai de todas as rodadas).

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Curva de perda MSE em escala log caindo rodada a rodada sobre favos de cera, com marcadores hexagonais">
</p>

## Como a colmeia decide

1. **Treino local:** cada cliente parte dos pesos globais e dá um
   passo em direção ao próprio alvo: `w_local = w + lr·(alvo − w)`
   (+ ruído determinístico de sinais alternados, se `ruido > 0`).
   O alvo — que representa os dados locais — **nunca sai do cliente**
   e nem aparece na resposta da API.
2. **Detecção do ruidoso:** o servidor mede a norma do delta
   (`‖w_local − w‖`) de cada cliente. Quem passa de
   `limiar_ruido × mediana das normas` (padrão: 3×) é **excluído
   daquela rodada**, com o motivo registrado; ele pode voltar na
   próxima se se comportar.
3. **FedAvg:** os pesos novos são a **média dos pesos locais dos
   aceitos, ponderada pelo número de exemplos** de cada um — quem
   treinou com mais exemplos locais pesa mais na colmeia.
4. **Perda e "precisão":** a perda é o MSE médio (ponderado por
   exemplos) entre os pesos novos e os alvos dos aceitos; a precisão
   de brinquedo é `100 / (1 + perda)` — didática, rotulada, sem
   nenhum exemplo classificado.

Validações claras: pelo menos 2 clientes, nomes únicos, exemplos
positivos, todos os alvos com a **mesma dimensão** (é o mesmo modelo!),
rodadas entre 1 e 100, taxa de aprendizado em (0, 1], limiar ≥ 1
(0 usa o padrão 3) e nada de NaN/infinito.

## Privacidade, sem propaganda

No aprendizado federado de verdade, os dados ficam no aparelho e só os
pesos viajam — é assim que, por exemplo, teclados de celular aprendem
sem mandar o que você digita para um servidor. Mas **não é mágica**:

- **Pesos podem vazar informação** sobre os dados: existem ataques de
  inversão de gradiente que reconstruem parte dos exemplos a partir
  das atualizações.
- Sistemas reais somam **agregação segura** (o servidor só vê a soma,
  não cada atualização) e **privacidade diferencial** (ruído calibrado
  com garantia matemática).
- **Nada disso está implementado aqui.** Esta colmeia é um modelo
  didático do fluxo — treino local, detecção simples de ruidoso e
  FedAvg — para você ver a mecânica funcionando, não um sistema de
  privacidade pronto para produção.

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara948 demo                        # colmeia fictícia da demonstração
./bin/ara948 treinar exemplo/colmeia.json  # suas rodadas federadas (JSON)
./bin/ara948 grafico assets/grafico.svg  # curva de perda SVG da demo
./bin/ara948 serve                       # colmeia web em 127.0.0.1:9480
./bin/ara948 --help                      # ajuda completa
```

Ou com Make: `make demo`, `make test`, `make serve`, `make check`
(testes + gráfico conferido byte a byte + demo + exemplo).

### Formato da entrada

```json
{
  "clientes": [
    {"nome": "Celular da Ana", "exemplos": 1200, "alvo": [1.0, -0.5, 0.8, 0.2], "ruido": 0},
    {"nome": "Aparelho do Zangão", "exemplos": 900, "alvo": [1.0, -0.5, 0.8, 0.2], "ruido": 2.5}
  ],
  "rodadas": 8,
  "taxa_aprendizado": 0.5,
  "pesos_iniciais": [0, 0, 0, 0],
  "limiar_ruido": 3
}
```

`pesos_iniciais` pode ser omitido (começa do zero) e `limiar_ruido: 0`
usa o padrão 3. Experimente subir o limiar para 1000 e veja o ruído
contaminar os pesos — é a detecção que protege a agregação.

## API local

Com `./bin/ara948 serve` (só `127.0.0.1:9480`, nada sai da máquina):

| Rota | O que faz |
|---|---|
| `GET /` | a colmeia: rainha central, favos hexagonais por cliente, abelhas animadas, zangão expulso, JSON editável |
| `GET /api/health` | `{"ok":true,"agente":"ara948","porta":9480,...}` |
| `GET /api/demo` | resultado completo da demo (rodadas, normas, pesos) |
| `POST /api/treinar` | recebe a entrada JSON e devolve o resultado das rodadas |

A resposta traz nomes, exemplos, normas, aceitos/excluídos e pesos
agregados — **nunca os alvos dos clientes**, do mesmo jeito que, no
federado real, os dados não viajam.

## Testes

```sh
make test   # go vet + go test
```

12 testes de verdade: FedAvg ponderado exato (`[0.5, 3]` conferido à
mão) e média simples, detecção do zangão em todas as rodadas da demo,
perda caindo rodada a rodada, contaminação sem detecção, 13 casos de
validação, limiar padrão, demo/gráfico determinísticos e o servidor
(health, página, demo, POST e erros 400/404/405).

## Privacidade desta ferramenta

Local e privada por construção: o servidor escuta só em
`127.0.0.1:9480`, não há CDN, fonte externa, telemetria nem chamada de
rede. Os clientes da demo são fictícios e nenhum dado pessoal é lido,
guardado ou transmitido.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
