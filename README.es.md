<p align="center"><img src="assets/demo.gif" alt="ARA 1848 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1848 logo" width="360"></p>

# ARA 1848 — Estimador de Taxi y Viajes Compartidos

**Bajada de bandera, por km, por minuto y tarifa dinámica — el precio detallado.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1848/actions/workflows/ci.yml/badge.svg)

## Qué hace

Estima tarifas de taxi y viajes compartidos desde tarifas que describes: bajada de bandera, precios por km y por minuto, tasa de reserva, multiplicador dinámico, distancia y minutos se convierten en tarifa detallada, rango de tráfico y nota de valor (0–100).

- Letrero de techo de taxi con franja de cuadros
- Tarifa dinámica aplicada con transparencia y avisos
- Rango de tarifa por tráfico, sin falsa precisión
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself

## Interfaz

![ARA 1848](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go 1.22+, standard library only)

```bash
./bin/ara1848 demo
./bin/ara1848 estimate exemplo/options.json
./bin/ara1848 grafico assets/grafico.svg
./bin/ara1848 serve   # http://127.0.0.1:18480
make check
```

## Demo determinista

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

## Pruebas

`make check` ejecuta las pruebas (cálculos del núcleo, diccionarios i18n con claves idénticas en EN/PT/ES, enlaces de los README, salud del servidor), regenera el gráfico con diff byte a byte y ejecuta la demo y el ejemplo.

## Privacidad

Se ejecuta solo en `127.0.0.1:18480`. Sin llamadas de red, sin CDN, sin telemetría; tus números nunca salen de la máquina.

## Límites honestos

Estimaciones desde tarifas que escribes — no es una cotización. Las tarifas reales dependen del operador, peajes, tráfico y regulación local; la dinámica cambia cada minuto.

## Licencia

MIT © 2026 allyxzs
