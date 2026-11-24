# Review

## Status

Self-review by the author. No independent reviewer has signed this repository.
What follows is what was checked, not an endorsement by a third party.

## Checked

- Every area named in `UPSTREAM.md` is exercised by at least one case, and
  every case is byte-compared, including the recorded exit codes.
- The jar's identity is recorded in `bench/JAR-PROVENANCE.md`, and a rebuild
  from the pinned source reproduces all 25 outputs
  (`bench/evidence/rebuild/corpus-diff.txt`).
- The port uses only the Go standard library.
- Expected outputs are never produced by the Go code (`UPSTREAM.md`).
- The surrogate handling documented in `port/jsoup/surrogate_test.go` keeps
  lone UTF-16 surrogates representable in a Go string.

## Known limits

- The jar is not byte-reproducible; the rebuild is behavioural evidence.
- The corpus is a behaviour sample, not the upstream test suite.
- The benchmark compares process runs, so Java and Go startup are included;
  this is stated in `bench/REPORT.md`.
- No fuzzing or property-based testing was run.

## Re-check

`./verify.sh` is the command a reviewer runs first. If it fails, the claim in
`PROOF.md` does not hold. The rebuild is the slower check for claim 4.
