<p align="center"><img src="assets/demo.gif" alt="ARA 1220 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1220 logo" width="120"></p>

# ARA 1220 — Gestor de Entregas

**Horários prometidos, status e indicadores de pontualidade por zona — uma linha do tempo de entregas que vive só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1220/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1220 organiza processos e indicadores de entregas a partir dos registros que você fornece: totais por status (entregue / pendente / falha), % no prazo, atraso médio, tentativas médias, indicadores por zona e linha do tempo ordenada pelo horário prometido. Horários são horas decimais do dia (`9.5` = 09:30); `deliveredHour` é `null` enquanto pendente ou com falha. O % no prazo conta entregues até o horário prometido; o atraso médio conta chegadas adiantadas como zero.

- Linha do tempo vertical de entregas com paradas em neon verde-menta (entregue / pendente / falha)
- Cartões de KPI: % no prazo, totais por status, atraso médio, tentativas médias
- Indicadores por zona com barras de pontualidade
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1220](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1220 demo
./bin/ara1220 demo --lang pt
./bin/ara1220 report exemplo/entregas.json
./bin/ara1220 grafico assets/grafico.svg
./bin/ara1220 serve   # http://127.0.0.1:12200
make check
```

## Demo determinística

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

## Entrada de exemplo

Veja [`exemplo/entregas.json`](exemplo/entregas.json) — dados fictícios fixos (data de referência 2026-12-17), totalmente offline. Formato: `{"deliveries":[{"id","zone","status","promisedHour","deliveredHour","attempts"}]}` com status `delivered|pending|failed`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1220","porta":12200}` |
| GET | `/api/demo` | relatório da demo determinística |
| POST | `/api/report` | relatório de `{"deliveries":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Organiza localmente os dados de entrega que você fornece. **Não** rastreia entregas em tempo real nem substitui um sistema de transportadora; os indicadores valem o que valem os registros que você alimenta.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
