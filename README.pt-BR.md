# ARA 1656 — Laboratório de Probabilidade Genética

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1656 logo">

> Quadros de Punnett e risco em heredograma, de forma visual.

## O que faz

Laboratório de Probabilidade Genética é um agente Go local e privado (pedigree chart board, acento #e879f9), com interface completa EN/PT/ES (inglês padrão, preferência salva), API JSON e CLI. Zero dependências, só biblioteca padrão, sem rede externa, sem telemetria.

## Demo

```bash
./bin/ara1656 demo
./bin/ara1656 cross exemplo/cruzamento.json
```

Input (`exemplo/cruzamento.json`):

```json
{
  "parent1": 1,
  "parent2": 1
}
```

Output:

```json
{
  "AA_percent": 25,
  "Aa_percent": 50,
  "aa_percent": 25,
  "carrier_percent": 50,
  "dominant_phenotype_percent": 75,
  "parent1": "Aa",
  "parent2": "Aa",
  "recessive_phenotype_percent": 25
}
```

![Print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1656 serve        # http://127.0.0.1:16560
./bin/ara1656 --version
./bin/ara1656 grafico assets/grafico.svg
make check
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1656","porta":16560}`
- `GET /api/demo` → deterministic offline demo result
- `POST /api/cross` → JSON body like `exemplo/cruzamento.json`, returns the analysis

## Testes

```bash
make test    # core logic + trilingual (EN/PT/ES keys, selector, README links)
make check   # tests + deterministic chart diff + demo + example
```

## Privacidade

Tudo roda na sua máquina em 127.0.0.1:16560. Nenhum dado sai do dispositivo; a demo usa dados fictícios fixos e funciona totalmente offline.

## Limites honestos

Modelo mendeliano de um gene com dominância completa. Não substitui aconselhamento genético nem orientação médica.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
