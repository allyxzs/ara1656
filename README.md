# ARA 1656 — Genetics Probability Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1656 logo">

> Punnett squares and pedigree risk, made visual.

## What it does

Genetics Probability Lab is a local-first Go agent for inheritance probability and pedigrees. It serves a dark premium dashboard (pedigree chart board, accent #e879f9) with a complete EN/PT/ES interface (English by default, preference saved), a JSON API and a CLI. Zero dependencies, standard library only, no external network, no telemetry.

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

![Screenshot](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run it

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

## Tests

```bash
make test    # core logic + trilingual (EN/PT/ES keys, selector, README links)
make check   # tests + deterministic chart diff + demo + example
```

## Privacy

Everything runs on your machine at 127.0.0.1:16560. No data leaves the device; the demo uses fixed fictional data and works fully offline.

## Honest limits

Single-gene Mendelian model with complete dominance. It does not replace genetic counseling or medical advice.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
