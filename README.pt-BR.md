<p align="center"><img src="assets/demo.gif" alt="ARA 1216 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1216 logo" width="120"></p>

# ARA 1216 — Consultor de Logística

**Descubra onde o fluxo trava: score de gargalo por etapa logística, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1216/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1216 (família ARA 12xx) diagnostica gargalos logísticos a partir dos números de etapa que você fornece — `id, stage, waitH, transitH, volume, capacity, delayRate, cost`. Para cada etapa, calcula um **score de gargalo 0–100**:

- **45%** utilização (`volume/capacity`, teto 1,2)
- **30%** tempo de espera (teto 12 h)
- **25%** taxa de atraso

Severidade: `crítico ≥ 75`, `alto ≥ 55`, `médio ≥ 35`, senão `baixo`. Também aponta o **fator dominante** (capacidade / agenda / passagem), estima as **horas potenciais economizadas** (`waitH × score/100 × 0,5`), ranqueia as etapas e monta um **plano de melhoria**.

- Rota de diagnóstico como herói: cada etapa pulsa com seu score ao longo do fluxo
- Barras de ranking de gargalos + plano de melhoria por etapa
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1216](assets/print.png)

## Gráfico gerado pelo próprio código

![grafico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão do Go.

```bash
./bin/ara1216 demo
./bin/ara1216 demo --json --lang pt
./bin/ara1216 diagnose exemplo/etapas.json
./bin/ara1216 grafico assets/grafico.svg
./bin/ara1216 serve   # http://127.0.0.1:12160
make check
```

## Demo determinística

Dados fictícios fixos (data de referência 2026-12-17), totalmente offline:

```text
ARA 1216 — Consultor de Logística (demo, 2026-12-17)
- Last mile      score  78.5  crítico  espera  9.6 h  uso  118%  atrasos  41%  fator capacidade  pode economizar 3.77 h
- Loading dock   score  71.0  alto     espera  7.5 h  uso  118%  atrasos  32%  fator capacidade  pode economizar 2.66 h
- Packing        score  55.0  alto     espera 10.8 h  uso   64%  atrasos  16%  fator agenda  pode economizar 2.97 h
- Picking        score  38.5  médio    espera  6.4 h  uso   52%  atrasos  12%  fator capacidade  pode economizar 1.23 h
- Line-haul      score  36.0  médio    espera  2.0 h  uso   40%  atrasos  64%  fator passagem  pode economizar 0.36 h
pior Last mile (78.5) · espera total 36.3 h · trânsito 23.2 h · custo 47400 · economia potencial 10.99 h · 1 críticos, 2 altos
```

## Exemplo de entrada

Veja [`exemplo/etapas.json`](exemplo/etapas.json) — `{"stages":[...]}` (array puro ou `{"etapas":[...]}` também funciona).

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1216","porta":12160}` |
| GET | `/api/demo` | diagnóstico da demo determinística |
| POST | `/api/diagnose` | diagnostica `{"stages":[...]}` |

## Testes

```bash
make test
make check   # vet + testes + diff do gráfico byte a byte + demo + diagnose do exemplo
```

## Privacidade

Roda só em `127.0.0.1:12160`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É uma **heurística sobre números que você fornece** — os pesos e tetos acima são regras práticas, não medições. **Não substitui** auditoria logística profissional, estudo de tempos e métodos nem observação no local, e as "horas potenciais economizadas" são uma estimativa para priorizar atenção, não economia garantida.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
