# ARA 1656 — Laboratorio de Probabilidad Genética

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1656 logo">

> Cuadros de Punnett y riesgo en pedigrí, de forma visual.

## Qué hace

Laboratorio de Probabilidad Genética es un agente Go local y privado (pedigree chart board, acento #e879f9), con interfaz completa EN/PT/ES (inglés por defecto, preferencia guardada), API JSON y CLI. Cero dependencias, solo biblioteca estándar, sin red externa, sin telemetría.

## Demostración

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

![Captura](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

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

## Pruebas

```bash
make test    # core logic + trilingual (EN/PT/ES keys, selector, README links)
make check   # tests + deterministic chart diff + demo + example
```

## Privacidad

Todo funciona en tu máquina en 127.0.0.1:16560. Ningún dato sale del dispositivo; la demostración usa datos ficticios fijos y funciona totalmente sin conexión.

## Límites honestos

Modelo mendeliano de un gen con dominancia completa. No sustituye el asesoramiento genético ni el consejo médico.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
