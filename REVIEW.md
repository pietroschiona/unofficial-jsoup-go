# Review

## Automated review — 2026-11-24

Reviewer: **Codex CLI 0.172.0**, run as `codex exec --sandbox read-only`,
model `opencode-go/deepseek-v4.1-flash`. This is an **automated** reviewer, not
a human: no person has signed this repository, and nothing here should be read
as a human endorsement. The agent could read and run commands but not modify
the tree.

Command, for anyone re-running it: `scripts/independent-review.sh <repo> <out>`
in the private factory, or directly
`codex exec -s read-only -C . "<the review prompt>"`. Reproducing the *checks*
needs only `./verify.sh`.

Scope: the working tree at the commit named below — corpus and gate, the
benchmark evidence, the documentation claims, and the CI configuration.

Limits: the agent did not re-run `bench/run.sh` end to end (about seven
minutes), did not re-run the Maven rebuild (needs Docker and network), did not
run the upstream jsoup test suite, and did not re-measure the benchmark. Its
CSS/XML/`clean` checks were spot samples. Those gaps are open, not closed.

### What the reviewer found, and what was done

1. `bench/evidence/results.json` has medians and p95 but no per-run samples, so
   the median cannot be recomputed from it. **Open** — the raw log is recorded
   in `bench/REPORT.md`.
2. The corpus exercises the HTML parser, not CSS selection, XML parsing or the
   `clean` safelists; `REVIEW.md` claimed otherwise and `VERIFY.md` now says so
   plainly. **Fixed in the text, open in the gate.**
3. `EVIDENCE.md` promised a `scripts/build-evidence.py --check` that was never
   committed. **Fixed**: the file now says the hash is recomputed by hand with
   `sha256sum`.
4. "25 inputs" contradicted the 91-case corpus. **Fixed** in `README.md`,
   `PROOF.md`, `UPSTREAM.md`, `VERIFY.md`.
5. Prose said `--setup` writes only to the cache and that one binary exposes
   four commands. **Fixed** in `README.md`; `verify.sh` header corrected.
6. `verify.sh` had a 120 s timeout on a run that takes ~85 s cold, and needed
   `git` without saying so. **Fixed**: 600 s, and the prerequisite is named in
   `VERIFY.md`.
7. `scripts/verify-negative.sh` was not in CI. **Fixed**: the workflow runs it
   after the gate.

## Checked

- Every corpus case is byte-compared, including the recorded exit codes.
- The jar's identity is recorded in `bench/JAR-PROVENANCE.md`, and a rebuild
  from the pinned source reproduced all 25 outputs of the corpus as it was
  then; the corpus has since grown to 91 cases
  (`bench/evidence/rebuild/corpus-diff.txt`).
- The port uses only the Go standard library.
- Expected outputs are never produced by the Go code (`UPSTREAM.md`).
- The surrogate handling documented in `port/jsoup/surrogate_test.go` keeps
  lone UTF-16 surrogates representable in a Go string.

## Known limits

- The jar is not byte-reproducible; the rebuild is behavioural evidence.
- The corpus is a behaviour sample, not the upstream test suite. CSS selection,
  XML parsing and `clean` safelists are covered by unit tests only.
- The benchmark compares process runs, so Java and Go startup are included;
  this is stated in `bench/REPORT.md`.
- No fuzzing or property-based testing was run.

## Re-check

`./verify.sh` is the command a reviewer runs first. If it fails, the claim in
`PROOF.md` does not hold. The rebuild is the slower check for claim 4.
