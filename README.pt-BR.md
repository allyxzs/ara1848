<p align="center"><img src="assets/demo.gif" alt="ARA 1848 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1848 logo" width="360"></p>

# ARA 1848 — Estimador de Táxi e Aplicativos

**Bandeirada, por km, por minuto e preço dinâmico — a tarifa detalhada.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1848/actions/workflows/ci.yml/badge.svg)

## O que faz

Estima tarifas de táxi e aplicativos a partir de tabelas que você descreve: bandeirada, valores por km e por minuto, taxa de reserva, multiplicador dinâmico, distância e minutos viram tarifa detalhada, faixa de trânsito e nota de valor (0–100).

- Letreiro de teto de táxi com faixa xadrez
- Preço dinâmico aplicado com transparência e alertas
- Faixa de tarifa para trânsito, sem falsa precisão
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interface

![ARA 1848](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go 1.22+, standard library only)

```bash
./bin/ara1848 demo
./bin/ara1848 estimate exemplo/options.json
./bin/ara1848 grafico assets/grafico.svg
./bin/ara1848 serve   # http://127.0.0.1:18480
make check
```

## Demo determinística

```text
ARA 1848 — Taxi and Rideshare Estimator (demo, 2026-12-18)
- RideApp Calm Hour         89.6  €14.94 (range €13.74–€16.73)       base €1.80 + 8.4 km €7.98 + 22 min €3.96, ×1.00 + fee €1.20 · €1.78/km
- City Taxi (metered)       84.6  €18.24 (range €16.78–€20.43)       base €3.50 + 8.4 km €9.24 + 22 min €5.50, ×1.00 + fee €0.00 · €2.17/km
- RideApp Standard          74.9  €20.44 (range €18.80–€22.89)       base €1.80 + 8.4 km €7.98 + 22 min €3.96, ×1.40 + fee €1.20 · €2.43/km
    ! surge is active — the same ride may cost less shortly
- Airport Fixed Fare        70.0  €28.00 (range €25.76–€31.36)       base €28.00 + 8.4 km €0.00 + 22 min €0.00, ×1.00 + fee €0.00 · €3.33/km
- Premium Sedan             50.4  €38.91 (range €35.80–€43.58)       base €6.00 + 8.4 km €15.96 + 22 min €8.80, ×1.20 + fee €2.00 · €4.63/km
    ! surge is active — the same ride may cost less shortly
5 fare options estimated · best value: RideApp Calm Hour
```

## JSON de entrada

```json
{"options":[{"name","base","perKm","perMin","bookingFee","surge","distanceKm","minutes"}]}
```

See `exemplo/options.json` for a complete fictional example (reference date 2026-12-18).

## API JSON local

- `GET /api/health` → `{"ok":true,"agente":"ara1848","porta":18480}`
- `GET /api/demo` → the deterministic demo as JSON
- `POST /api/estimate` (alias `POST /api/analyze`) with the input JSON above → ranked report

## Testes

`make check` roda os testes (cálculos do núcleo, dicionários i18n com chaves idênticas em EN/PT/ES, links dos READMEs, saúde do servidor), regenera o gráfico com diff byte a byte e roda a demo e o exemplo.

## Privacidade

Roda só em `127.0.0.1:18480`. Sem chamadas de rede, sem CDN, sem telemetria; seus números nunca saem da máquina.

## Limites honestos

Estimativas a partir de tabelas que você digita — não é orçamento. Tarifas reais dependem da operadora, pedágios, trânsito e regulação local; o dinâmico muda a cada minuto.

## Licença

MIT © 2026 allyxzs
