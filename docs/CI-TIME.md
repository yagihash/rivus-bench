# CI time of the Go job

Measured from the `go` job of `.github/workflows/ci.yml` (ubuntu-latest, run 47167393808 of PR #25; step start/end timestamps from `gh run view --json jobs`). Compared with the estimate table of [DESIGN.md §6](DESIGN.md#6-ci).

Size at the time: 24 Go fixtures (24 fixture dirs, 56 top-level functions, 49 truth files, 73 table rows, 58 kinds). The end state is about 330 fixtures and 1,600 functions.

| Step | Measured | §6 estimate (Go, at ~330 fixtures) |
|---|---|---|
| job setup, `cicd-sensor`, checkout | 12 s | not in the table |
| `setup-go` (module and build cache) | 2 s | 0.3 min |
| `go test ./...` (compiles the harness and the fixtures) | 44 s | included in "compile fixtures", 0.5 min |
| lister + `check-grammar` | 1 s | <0.1 min |
| `generate` + diff | 1 s | <0.1 min |
| `take-truth -twice` + diff (compile, run, run again) | 7 s | 0.3 min x 2 plus compile |
| post steps | 6 s | not in the table |
| **job total** | **~1 min 12 s** | **~2.5 min** |

## Projection to ~330 fixtures

Assume the variable steps grow linearly with the fixture count (x13.75 from 24) and the constant part (setup, sensor, post steps, about 20 s) does not:

| Step | Projected |
|---|---|
| `go test ./...` | ~10 min if all 44 s were per-fixture; this is an upper bound |
| `take-truth -twice` | ~1.6 min |
| lister, check-grammar, generate | ~0.3 min |

`go test ./...` is the number to watch: the measured 44 s is mostly a cold compile of the harness and its tests (fixed cost), so the true projection is lower, but it cannot be separated from one measurement. Re-measure when the fixture count has roughly doubled; if `go test` dominates, run the fixture packages with `-gcflags=all=-l` as §6 assumes or split them from the harness tests. The §6 estimate (~2.5 min) is therefore not contradicted, and the 10-minute budget holds in the projection of the other steps with a wide margin.

The committed truth (taken on macOS) was identical to what CI made: no diff on linux/amd64.
