# ARA 1596 — Legal Glossary Trilingual

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Legal words, clear in three languages.

## What it does

Legal Glossary Trilingual — glossary law cards. Local-first, private, zero dependencies, Go standard library only. Interface complete in English (default), Portuguese and Spanish, with a visible EN/PT/ES selector and saved preference.

## Demo (real output)

```json
{
  "total": 18,
  "matches": [
    {
      "en": "contract",
      "pt": "contrato",
      "es": "contrato",
      "category": "civil",
      "def_en": "A binding agreement between parties.",
      "def_pt": "Acordo vinculante entre partes.",
      "def_es": "Acuerdo vinculante entre partes.",
      "definition": "A binding agreement between parties."
    }
  ],
  "match_count": 1,
  "categories": {
    "civil": 4,
    "courts": 2,
    "disputes": 2,
    "family": 1,
    "procedure": 6,
    "rights": 1,
    "sources": 2
  },
  "query": "contract",
  "lang": "en"
}
```

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run

```sh
./bin/ara1596 demo
./bin/ara1596 search exemplo/dados.json
./bin/ara1596 grafico assets/grafico.svg
./bin/ara1596 serve   # http://127.0.0.1:15960
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1596","porta":15960}`
- `GET /api/demo`
- `POST /api/search` with the example JSON shape.

## Tests

```sh
make check
```

Tests cover the core logic, the three UI dictionaries (same keys in EN/PT/ES), the language selector, and that the three READMEs exist and link to each other.

## Privacy

Runs only on `127.0.0.1:15960`. No external network, no CDN, no telemetry, no accounts. Your data stays on your machine.

## Honest limits

Honest limit: this is an organizational and educational tool only. It does not provide legal advice, does not create a lawyer–client relationship, and does not replace a qualified lawyer, legal aid service, court, or official source. Verify deadlines, dates and terms for your jurisdiction.

Fictional demo data only; reference dates are fixed for reproducibility. General information may not match your jurisdiction, court, clinic or official calendar.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
