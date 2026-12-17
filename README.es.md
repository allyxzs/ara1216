<p align="center"><img src="assets/demo.gif" alt="ARA 1216 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1216 logo" width="120"></p>

# ARA 1216 — Consultor de Logística

**Descubre dónde se atasca el flujo: score de cuello de botella por etapa logística, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1216/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1216 (familia ARA 12xx) diagnostica cuellos de botella logísticos desde los números de etapa que aportas — `id, stage, waitH, transitH, volume, capacity, delayRate, cost`. Para cada etapa calcula un **score de cuello de botella 0–100**:

- **45%** utilización (`volume/capacity`, tope 1,2)
- **30%** tiempo de espera (tope 12 h)
- **25%** tasa de retraso

Severidad: `crítico ≥ 75`, `alto ≥ 55`, `medio ≥ 35`, si no `bajo`. También señala el **factor dominante** (capacidad / horario / entrega), estima las **horas potenciales ahorradas** (`waitH × score/100 × 0,5`), ordena las etapas y arma un **plan de mejora**.

- Ruta de diagnóstico como héroe: cada etapa pulsa con su score a lo largo del flujo
- Barras de ranking de cuellos de botella + plan de mejora por etapa
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1216](assets/print.png)

## Gráfico generado por el propio código

![grafico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar de Go.

```bash
./bin/ara1216 demo
./bin/ara1216 demo --json --lang es
./bin/ara1216 diagnose exemplo/etapas.json
./bin/ara1216 grafico assets/grafico.svg
./bin/ara1216 serve   # http://127.0.0.1:12160
make check
```

## Demo determinista

Datos ficticios fijos (fecha de referencia 2026-12-17), totalmente sin conexión:

```text
ARA 1216 — Consultor de Logística (demo, 2026-12-17)
- Last mile      score  78.5  crítico  espera  9.6 h  uso  118%  retrasos  41%  factor capacidad  podría ahorrar 3.77 h
- Loading dock   score  71.0  alto     espera  7.5 h  uso  118%  retrasos  32%  factor capacidad  podría ahorrar 2.66 h
- Packing        score  55.0  alto     espera 10.8 h  uso   64%  retrasos  16%  factor horario  podría ahorrar 2.97 h
- Picking        score  38.5  medio    espera  6.4 h  uso   52%  retrasos  12%  factor capacidad  podría ahorrar 1.23 h
- Line-haul      score  36.0  medio    espera  2.0 h  uso   40%  retrasos  64%  factor entrega  podría ahorrar 0.36 h
peor Last mile (78.5) · espera total 36.3 h · tránsito 23.2 h · coste 47400 · ahorro potencial 10.99 h · 1 críticos, 2 altos
```

## Ejemplo de entrada

Mira [`exemplo/etapas.json`](exemplo/etapas.json) — `{"stages":[...]}` (un array puro o `{"etapas":[...]}` también funciona).

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1216","porta":12160}` |
| GET | `/api/demo` | diagnóstico de la demo determinista |
| POST | `/api/diagnose` | diagnostica `{"stages":[...]}` |

## Pruebas

```bash
make test
make check   # vet + pruebas + diff del gráfico byte a byte + demo + diagnose del ejemplo
```

## Privacidad

Corre solo en `127.0.0.1:12160`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es una **heurística sobre números que aportas** — los pesos y topes de arriba son reglas prácticas, no mediciones. **No sustituye** una auditoría logística profesional, un estudio de tiempos y métodos ni la observación en el lugar, y las "horas potenciales ahorradas" son una estimación para priorizar la atención, no un ahorro garantizado.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
