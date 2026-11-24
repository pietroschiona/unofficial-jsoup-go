# Host del benchmark

Ogni numero in `README.md`, `REPORT.md` e `PUBLIC.json` vale su **questa** macchina e a **questa**
data. Non è un numero universale: senza host, un numero non è verificabile.

| Campo | Valore |
|---|---|
| CPU | AMD Ryzen 7 5825U (8 core / 16 thread, 2,0 GHz base) |
| Governor | `powersave` — frequenza variabile; colpisce allo stesso modo i due lati misurati nella stessa sessione |
| Load average | 9,7 / 10,0 / 10,2 (1/5/15 min), rilevato 2026-11-24 20:03 — macchina condivisa |
| Sistema | Ubuntu 26.04.1 LTS, kernel 7.0.0-43-generic x86_64 |
| Toolchain | Go 1.25.1 · Java 25 runtime (il jar ha class file major 61, target Java 17) |
| Metrica | `wall` — tempo di parete per processo, **avvio incluso** su entrambi i lati |
| Data | 2026-11-24 |

## File prodotti

- `bench/results.json` — la run che `./bench/run.sh` scrive ogni volta: campioni per lato, mediane, p95, floor.
- `bench/evidence/results.json` — la run **registrata** come evidenza: mediane e p95, hash in `EVIDENCE.md`.
- `bench/PUBLIC.json` — la stringa pubblicata, derivata dalle run osservate.

## Come si riproduce

```
./bench/run.sh
```

## Smoke su CI

`.github/workflows/bench-smoke.yml` si lancia a mano (`workflow_dispatch`) su un runner GitHub
condiviso: serve a vedere che il bench **gira**, non a misurare. Il suo output **non è una misura**
e non va citato da nessuna parte.

## Cosa può falsare il rapporto

- Il governor `powersave` fa variare la frequenza: il rapporto regge perché i due lati sono
  alternati nella stessa sessione, non perché la macchina sia stabile.
- Il carico di fondo (~10) allunga i tempi assoluti; `run.sh` serializza i lati, quindi il rapporto
  resta confrontabile, i secondi assoluti no.
- Java e Go pagano l'avvio del processo: è dentro la metrica `wall` per scelta, non per errore.
