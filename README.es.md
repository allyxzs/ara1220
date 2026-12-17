<p align="center"><img src="assets/demo.gif" alt="ARA 1220 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1220 logo" width="120"></p>

# ARA 1220 — Gestor de Entregas

**Horarios prometidos, estados e indicadores de puntualidad por zona — una línea de tiempo de entregas que vive solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1220/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1220 organiza procesos e indicadores de entregas a partir de los registros que aportas: totales por estado (entregada / pendiente / fallida), % a tiempo, retraso medio, intentos medios, indicadores por zona y línea de tiempo ordenada por la hora prometida. Las horas son horas decimales del día (`9.5` = 09:30); `deliveredHour` es `null` mientras está pendiente o fallida. El % a tiempo cuenta entregadas hasta la hora prometida; el retraso medio cuenta las llegadas anticipadas como cero.

- Línea de tiempo vertical de entregas con paradas en neón verde menta (entregada / pendiente / fallida)
- Tarjetas KPI: % a tiempo, totales por estado, retraso medio, intentos medios
- Indicadores por zona con barras de puntualidad
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1220](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1220 demo
./bin/ara1220 demo --lang pt
./bin/ara1220 report exemplo/entregas.json
./bin/ara1220 grafico assets/grafico.svg
./bin/ara1220 serve   # http://127.0.0.1:12200
make check
```

## Demo determinista

```text
ARA 1220 — Delivery Manager (demo, 2026-12-17)
- D-101 North  delivered promised 09:00 delivered 08:30 attempts 1 delay 0.00 h
- D-102 Center delivered promised 09:30 delivered 10:15 attempts 2 delay 0.75 h
- D-103 South  delivered promised 10:00 delivered 10:00 attempts 1 delay 0.00 h
- D-104 East   pending   promised 11:00 delivered --:-- attempts 1 delay 0.00 h
- D-105 West   delivered promised 11:30 delivered 12:30 attempts 3 delay 1.00 h
- D-106 North  failed    promised 12:00 delivered --:-- attempts 3 delay 0.00 h
- D-107 South  delivered promised 13:00 delivered 12:45 attempts 1 delay 0.00 h
- D-108 East   delivered promised 14:00 delivered 14:30 attempts 2 delay 0.50 h
- D-109 Center pending   promised 15:00 delivered --:-- attempts 1 delay 0.00 h
- D-110 West   delivered promised 16:00 delivered 15:30 attempts 1 delay 0.00 h
total 10 · delivered 7 · pending 2 · failed 1 · on time 57.14% · avg delay 0.32 h · avg attempts 1.60
zone Center total 2 · delivered 1 · on time 0.00% · avg delay 0.75 h · avg attempts 1.50
zone East   total 2 · delivered 1 · on time 0.00% · avg delay 0.50 h · avg attempts 1.50
zone North  total 2 · delivered 1 · on time 100.00% · avg delay 0.00 h · avg attempts 2.00
zone South  total 2 · delivered 2 · on time 100.00% · avg delay 0.00 h · avg attempts 1.00
zone West   total 2 · delivered 2 · on time 50.00% · avg delay 0.50 h · avg attempts 2.00
```

## Entrada de ejemplo

Mira [`exemplo/entregas.json`](exemplo/entregas.json) — datos ficticios fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Formato: `{"deliveries":[{"id","zone","status","promisedHour","deliveredHour","attempts"}]}` con estado `delivered|pending|failed`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1220","porta":12200}` |
| GET | `/api/demo` | informe de la demo determinista |
| POST | `/api/report` | informe de `{"deliveries":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Organiza localmente los datos de entrega que aportas. **No** rastrea entregas en tiempo real ni sustituye un sistema de transportista; los indicadores valen lo que valen los registros que introduces.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
