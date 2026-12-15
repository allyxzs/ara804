<p align="center">
  <img src="assets/logo.svg" width="150" alt="Leque de amostras de tinta aberto sobre a mesa de prova, com régua de metal">
</p>

<h1 align="center">ARA 804 — Design de Marcas</h1>

<p align="center"><em>Da ideia ao letreiro, sem sair da mesa de prova.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="O leque de tintas abre sobre o papel kraft e o carimbo PROVA Nº 804 desce na folha do Café Aurora">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Mesa de prova: folha com o monograma do Café Aurora à esquerda, leque de cinco amostras com contraste WCAG à direita">
</p>

O **Design de Marcas** monta uma **identidade visual completa a partir de
uma ideia** — nome + uma cor — **100% na sua máquina**: monograma
geométrico construído sobre grade, paleta por harmonia de cor com
**contraste WCAG calculado**, escala tipográfica modular, sugestões de
nomes e slogans, e a **folha de marca (brand sheet) em SVG** pronta para
exportar. Nada de nuvem, conta ou telemetria: é a mesa de prova do
ateliê de letreiros, com papel kraft, régua de metal, carimbos, potes de
tinta e o leque de amostras aberto.

É o agente **804** da família ARA (8xx Criação & Mídia): Go só com a
biblioteca padrão, determinístico — **o mesmo nome + a mesma cor geram
byte a byte a mesma identidade**, em qualquer máquina ou clone.

## A prova de demonstração

`./bin/ara804 demo` carimba a marca fictícia **Café Aurora** a partir do
laranja queimado `#C7512C` (vermelho telha), harmonia análoga, e imprime
sempre os mesmos valores:

- **Iniciais:** `CA` · **forma:** *quadrado girado* — losango inscrito no
  quadrado da grade, placa de letreiro (a forma é escolhida por uma
  semente estável do nome, entre arco + barra, círculo partido,
  triângulo + ponto, quadrado girado, anel + cunha e escada de blocos).

| Amostra | Papel | Hex | Matiz | Contraste s/ branco | Nível | Texto recomendado |
|---|---|---|---|---|---|---|
| Base | principal | `#C7512C` | 14,3° | 4,52 | AA | preto |
| Vizinha fria | apoio | `#C72C55` | 344,1° | 5,36 | AA | branco |
| Vizinha quente | destaque | `#C79E2C` | 44,1° | 2,51 | insuficiente | preto |
| Papel | fundo | `#F2EAE8` | 12,0° | 1,19 | insuficiente | preto |
| Tinta | texto | `#431B0F` | 13,8° | 14,98 | AAA | branco |

Repare na lição da mesa: a vizinha quente é linda no leque, mas com
contraste 2,51 sobre branco ela **não serve para texto** — serve para
destaque gráfico, com texto preto por cima (8,36). É para isso que o
contraste é calculado, não chutado.

**Escala tipográfica modular** (razão 1,25 — terça maior — sobre 16px):
legenda 12,8px · texto 16,0px · destaque 20,0px · subtítulo 25,0px ·
título 31,3px · letreiro 39,1px.

**Nomes e slogans da mesma semente** (combinação de morfemas):
*Vela Oficina — A casa do pão bem-feito.* · *Rio Quintal — O detalhe
feito à mão, todos os dias.* · *Ilha Papelaria — A casa do detalhe
bem-feito.* …

Monograma SVG da demo: **750 bytes** · folha de marca SVG: **3.519 bytes**.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Leque de tintas da demo gerado pelo próprio código, com hex e contraste de cada amostra">
</p>

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara804 demo                                  # prova do Café Aurora
./bin/ara804 marca "Café Aurora" --cor '#C7512C'   # identidade completa em JSON
./bin/ara804 marca "Padaria do Zé" --cor '#1D6F5F' \
    --harmonia triadica --folha folha.svg          # + folha de marca exportável
./bin/ara804 paleta '#33415C' complementar         # só a paleta + contraste
./bin/ara804 nomes 804 8                           # nomes/slogans por semente
./bin/ara804 grafico                               # regenera assets/grafico.svg
./bin/ara804 serve                                 # mesa web em http://127.0.0.1:8040
./bin/ara804 help                                  # ajuda completa
```

O lançador `bin/ara804` compila o binário na primeira chamada (e quando
o código muda). Também dá para usar o `Makefile`: `make demo`,
`make serve`, `make test`, `make check`, `make assets`. Um pedido de
exemplo mora em [`exemplo/marca-exemplo.txt`](exemplo/marca-exemplo.txt).

### As três harmonias

| Harmonia | Parceiros da cor base | Clima |
|---|---|---|
| `analoga` | vizinhas a ±30° no círculo cromático | coeso, natural |
| `complementar` | oposta a 180° (+ versão suave) | contraste vibrante |
| `triadica` | +120° e +240° | lúdico, equilibrado |

Toda paleta sai com 5 amostras: base (principal), dois parceiros
(apoio/destaque), **papel** (fundo claro derivado) e **tinta** (texto
escuro derivado) — cada uma com matiz, contraste sobre branco e preto,
nível WCAG (AAA ≥ 7 · AA ≥ 4,5 · AA grande ≥ 3) e a cor de texto
recomendada.

## A mesa de prova web

`./bin/ara804 serve` abre a mesa em **http://127.0.0.1:8040** — só nesta
máquina, nunca na rede. A interface é a mesa física do ateliê: tampo de
**papel kraft** com **régua de metal** numerada na borda, **folha de
prova** presa com fita crepe (monograma sobre a grade de construção,
carimbo *PROVA Nº 804*), **leque de amostras** aberto em torno do rebite
(clicar numa amostra a promove a cor base), **potes de tinta** e o
**bloco de pedidos** pautado onde você escreve nome, cor e harmonia e
aperta **CARIMBAR IDENTIDADE**. Dá para baixar a folha de marca e o
monograma em SVG. Tudo desenhado à mão em CSS/SVG, fontes do sistema,
zero CDN — funciona offline.

### API JSON

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | a mesa de prova (HTML) |
| `/api/health` (ou `/api/saude`) | GET | `{"status":"ok", ...}` |
| `/api/demo` | GET | a identidade completa do Café Aurora |
| `/api/paleta?cor=%23C7512C&harmonia=complementar` | GET | paleta + contraste |
| `/api/marca` | POST | `{"nome":"...","cor":"#RRGGBB","harmonia":"analoga"}` → identidade completa (monograma e folha em SVG embutidos) |

Respostas: `200` sucesso, `400` nome vazio/longo, cor ou harmonia
inválida, `404` rota desconhecida, `405` método errado. Toda resposta
leva `Cache-Control: no-store` e o servidor **não registra requisições**.

```sh
curl -s -X POST http://127.0.0.1:8040/api/marca \
  -H 'Content-Type: application/json' \
  -d '{"nome":"Café Aurora","cor":"#C7512C","harmonia":"analoga"}'
```

## Como funciona por dentro

- **Cor de verdade** (`cor.go`): hex ↔ RGB ↔ HSL, harmonias por rotação
  de matiz e contraste WCAG 2.x pela luminância relativa sRGB
  linearizada (preto × branco = 21,00, conferido em teste).
- **Monograma** (`marca.go`): iniciais do nome (pulando conectivos como
  "de/do/&") + uma de seis formas geométricas combináveis escolhida por
  hash FNV-1a do nome, desenhada sobre grade de construção
  (círculos-guia, eixos, quadrado tracejado) — como prova de ateliê.
- **Tipografia**: escala modular de razão 1,25 com papéis de uso.
- **Nomes/slogans**: morfemas combinados por um LCG próprio com semente
  — mesma semente, mesmas sugestões, sem repetir nome.
- **Folha de marca**: SVG 820×580 com monograma, paleta anotada com
  contraste, escala tipográfica e slogan — o brand sheet exportável.
- `assets/grafico.svg` é gerado pelo **próprio código** (comando
  `grafico`), determinístico byte a byte; `print.png`/`demo.gif` são
  desenhados por `tools/make_assets.py` (PIL) a partir da saída real da
  demo.

## Testes

```sh
make test    # go vet + go test ./... (14 testes)
make check   # testes + grafico confere byte a byte + demo
```

Os testes cobrem parse de hex, contraste WCAG (21,00 preto×branco),
ida-e-volta HSL, as três harmonias (matizes a ±30°/180°/120°+240°),
iniciais e forma determinística, monograma/folha, escala tipográfica,
nomes com semente sem repetição, demo/gráfico determinísticos e o
servidor (saúde, demo, página sem CDN, marca/paleta e erros 400/404/405).

## Privacidade

Local e privado por construção: sem rede externa, sem CDN, sem conta,
sem telemetria. A ideia da sua marca não sai desta máquina — o servidor
escuta só em `127.0.0.1:8040`.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [`LICENSE`](LICENSE).
