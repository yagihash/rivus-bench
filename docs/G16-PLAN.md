# G16 plan: representative propagation through the standard library

Status: a plan, docs only. No template, fixture, truth, harness, CI or DESIGN.md change. **No other G16 task is queued until the user has reviewed it** (questions: section 7).

G10 chose not to cover the std library: the rows are syntax kinds, and the string variants (DESIGN.md §4.3) check only the few std calls that a row needs (`strings.Map`, `fmt.Sprintf`, `slices.SortFunc`, ...). A tool with general std models still needs a ground truth of **which std functions carry a value**. G16 picks **representative functions per kind** (not full coverage) so that one can measure "does the tool know functions of this kind". It reuses what G10, G13 and G15 fixed and does not repeat it: the string source and sink (`sourceString()` / `sinkString`, source forms `src-1`, `src6`, `src-37`, `src1000`), the "the sink changes when only the source changes" rule (§4), the `d()` walk, the calls truth taken from the flow runs, the two-way check of G15 ([G15-PLAN.md](G15-PLAN.md) 3.1), the CI jobs `combos-<lang>`, and one minor release per language.

Out of scope: collections, I/O and concurrency std (a later goal if needed), third-party packages, a tool adapter, scoring. G17 is not started.

## 1. Kinds and functions

Build order: (1) string transforms, (2) formatting, (3) encoding/decoding, (4) error wrapping. Standard library only: Go `strings`, `fmt`, `strconv`, `encoding/*`, `net/url`, `errors`; Dart `dart:core`, `dart:convert`; Rust `std` (no `serde`, no `base64` crate).

**Carry classes** (3 and 4 say how the run decides them): `whole` (the sink differs for every source value: the function moves the whole value, possibly changed, e.g. `ToUpper`); `part` (the sink differs for some source values and is equal for others: a piece of the value, e.g. text before a separator); `derived` (the sink is an `int` and differs: a property of the value, e.g. its length); `none` (the sink does not change for any source value: the unreached control). Every kind has, per language, at least: the most used function (marked **M**), one `whole`, one `part`, one `none`.

A function with the source in more than one operand gets one variant per operand (`@s`, `@old`, ...): `ReplaceAll(s, old, new)` carries `s` and `new`, and never `old` when the constant `s` does not contain it.

### 1.1 String transforms (`strings`)

| function | Go | Dart | Rust | class, why |
|---|---|---|---|---|
| case | `strings.ToUpper` **M**, `ToLower` | `toUpperCase`, `toLowerCase` | `to_uppercase`, `to_lowercase` | whole; the most used transform |
| trim | `strings.TrimSpace` **M**, `TrimPrefix` | `trim`, `substring` | `trim`, `strip_prefix` | whole (nothing to trim); a `part` when the prefix is a piece of the source |
| replace | `strings.ReplaceAll` `@s`, `@new`, `@old` | `replaceAll` `@s`, `@new`, `@old` | `replace` `@s`, `@new`, `@old` | `@s`, `@new` whole; `@old` none (constant `s` has no match) |
| split, join | `strings.Split`, `strings.Join` | `split`, `join` | `split`, `join` (`Vec<&str>`), `splitn` | `part` (the piece before the separator: two source values give the same piece); `join` of one element: whole; `Join@sep` none (one element has no separator) |
| slice | `strings.Cut` (before and after) | `substring` | `str::get(..)`, `char_indices` | `part` before, whole after (the digits are after `src`) |
| repeat, pad | `strings.Repeat` | `padLeft`, `*` | `repeat` | whole; the count slot is an `int` selector (§4.3 `int_slots`) |
| search | `strings.HasPrefix(s, "src")` | `startsWith('src')` | `starts_with("src")` | none: every source form starts with `src`, so the bool is constant. The run decides this, the table does not claim it |
| search | `strings.Index`, `len(s)` | `indexOf`, `length` | `find`, `len` | derived (an `int` sink); a bool is sunk as `0`/`1` by a template `if` |

About 14 functions per language, 20 to 24 variants. Missing: none; Go has no `substring` (slicing `s[a:b]` is the syntax row `SliceExpr`, already covered, so `strings.Cut` stands for it); Rust `split`/`join` return an iterator or `Vec`, the sink takes the one element, which is the language's form.

### 1.2 Formatting

| function | Go | Dart | Rust | class, why |
|---|---|---|---|---|
| format | `fmt.Sprintf("%s", v)` **M** (`@arg`, `@format`) | `'$v'` and `'${v}'` interpolation **M** | `format!("{}", v)` **M** | `@arg` whole; `@format` (the source is the format string) whole when the string has no verb; none when it has none and the arguments are constant |
| verbs | `%q`, `%x`, `%v` of a string | `.toString()`, `'${v.length}'` | `{:?}`, `{:x}` of bytes | whole (quoted, hex); `length` derived |
| builder | `strings.Builder` `WriteString` + `String` | `StringBuffer` `write` + `toString` | `write!(s, ...)` on a `String`, `push_str` | whole; the builder is a stored value, so the path is a store and a load of one object |
| builder control | a second `Builder` | a second `StringBuffer` | a second `String` | none (`wrong-instance` of G15) |
| number | `strconv.Itoa`, `strconv.Quote` | `int.toString`, `toStringAsFixed` | `to_string` | int source to string sink; `Quote` whole |

About 8 functions per language, 10 to 12 variants. Missing: none. Go has no interpolation (`Sprintf` and `+` stand for it); Dart has no `printf` in `dart:core`, and the interpolation is the syntax row `StringInterpolation`, so the Dart entry here adds `StringBuffer` and `toString` and not a second row for the syntax.

### 1.3 Encoding and decoding

| function | Go | Dart | Rust | class, why |
|---|---|---|---|---|
| JSON | `json.Marshal` **M**, `Unmarshal` (a struct with one string field) | `jsonEncode` **M**, `jsonDecode` | omitted | whole (encode, and decode of the encoded value); `part`: a second field that the source is not in is none (`other-field`) |
| base64 | `base64.StdEncoding.EncodeToString`, `DecodeString` | `base64Encode`, `base64Decode` | omitted | whole; `part` when `Decode` gets a prefix of the encoding |
| URL | `url.QueryEscape` **M**, `QueryUnescape` | `Uri.encodeComponent`, `decodeComponent` | omitted | whole |
| hex | `hex.EncodeToString` | `codeUnits` + `toRadixString(16)` | `{:02x}` of `as_bytes()`, `u8::from_str_radix` | whole |
| bytes, number | `[]byte(s)`, `strconv.Atoi` | `utf8.encode`/`decode`, `int.parse` | `from_utf8`, `from_utf8_lossy`, `parse::<i64>` | `Atoi` of the source form: an error value, none or derived, decided by the run |
| escape | `strconv.Quote` | `String.codeUnitAt` | `escape_default`, `escape_debug` | whole |

Go about 8 functions, Dart about 8, Rust about 6.

**Rust has no JSON, base64 or URL escaping in `std`.** They are omitted, with the reason `n/a: std has no <kind> (a crate such as serde is third-party)` in the coverage row; no encoder is written in the repository (that would be code the tool has to model, not std). The Rust kind is what `std` has: hex by formatting, `from_utf8`, `parse`, `escape_*`. Decode needs a string that was encoded: the template encodes the source and decodes it in the same variant (a round trip), so no constant is hand-written as "an encoded value"; a `@encoded` variant is the encoder's output stored in a variable.

### 1.4 Error wrapping

| function | Go | Dart | Rust | class, why |
|---|---|---|---|---|
| make | `errors.New(s)`, `.Error()` **M** | `Exception(s)`, `.toString()` | `Box<dyn Error>::from(s)`, `.to_string()` | whole (Dart: with the prefix `Exception: `) |
| wrap | `fmt.Errorf("op: %w", err)` **M** | `Error.throwWithStackTrace(e, st)` and a catch | `io::Error::new(kind, s)` (the error type only, no I/O) | whole |
| unwrap | `errors.Unwrap`, `errors.Join` | none (below) | `Error::source`, `io::Error::into_inner` | whole when the wrapped error holds the source |
| test | `errors.Is(err, target)`, `errors.As` | `e is FormatException` | `downcast_ref` | none (a type or sentinel test: the result does not depend on the text) |
| message | `err.Error()` of `strconv.ParseInt` | `FormatException(msg, src).source`, `.message` | `ParseIntError::to_string` | `source` whole; the library's own message none or `part` |

About 6 functions per language. **Dart has no `errors.Unwrap` or `source()` in `dart:core`**: a wrapped cause is a field of a user class, which is user code, not std. It is omitted with `n/a: dart:core has no wrapped-cause chain`; `FormatException.source` and `Error.throwWithStackTrace` stand for it. Rust `Error::source` needs a type: the template uses `io::Error::new` and `Box<dyn Error>`, which are std types, and does not define its own error type.

## 2. Why these

Chosen by use first (the most used function of the kind, **M**), then by what the representative shows (a whole carrier, a part carrier, a derived property, a none control), then by being the same idea in the three languages so a table row has a neighbour. A function is dropped only for a language/std reason (named above), never because it is hard to run: that is `todo`. A function that carries by a side channel (`len`, a bool) is kept as `derived`, not dropped: G10 already keeps comparisons (`type: string, sink_type: int`) as flows.

## 3. Truth shape

**A new tree**, `stdlib/<lang>/`, as `combos/` and `programs/` were: `fixtures/`, `truth/`, `perf/`, `combos/` and `programs/` stay byte-identical, and a tree of its own keeps these rows greppable as one set, outside the syntax-kind coverage.

```
stdlib/<lang>/_meta.json                 toolchain, flow_sources, schema
stdlib/<lang>/<kind>/                    one fixture per kind: fixture.<ext>, main.<ext>, (Rust: Cargo.toml)
stdlib/<lang>/truth/<kind>.flow.jsonl    one row per variant
stdlib/<lang>/truth/<kind>.calls.jsonl   taken from the flow runs, as for combos
templates/<lang>/stdlib/<kind>.json      the table (below)
```

`<kind>` is `strings`, `format`, `encoding`, `errors`. Commands: `harness gen-stdlib -lang <l>`, `take-truth -lang <l> -set stdlib [-only <kind>]`, `check-grammar -lang <l> -set stdlib`. No `uses.kinds`: the G15 Dart check started the analyzer twice (84 s); the stdlib set does not list syntax kinds and starts no analyzer.

**The table** is a meaning table in the form of §4 (slots, `body`, `flows`, `type`, `sink_type`, `int_slots`), one entry per function operand: `{"row": "strings.ToUpper@s", "std": "strings.ToUpper", "pkg": "strings", "kind": "strings", "body": [...], "flows": [{"id", "from", "to", "via": "std-call", "carry": "whole"}]}`. It reuses the loader and generator of the meaning tables (`harness/table`, `harness/gen`) so the string lane is not written again; what is new is the fields `std`, `pkg`, `kind` and `carry`, and the closed list of kinds. The body is the function call and nothing else: the table says what the language's std says, as in §4 rule 1, and is short (one line of body per variant). A `carry` is a claim that the run checks (4).

**The row** has the flow-row fields of §3 plus: `id` `<kind>--<func>@<operand>` (lower case, for example `strings--toupper@s`, stable); `std_func` (`strings.ToUpper`, `String.toUpperCase`, `str::to_uppercase`); `std_pkg` (the import path or library); `std_kind` (one of the four, so a tool can filter by kind: `grep '"std_kind":"encoding"'`); `carry` (`whole`, `part`, `derived`, `none`; **observed**, 4); `verbatim` (observed: every sink string contains the pass's source string). `flow` is `true` for `whole`, `part` and `derived`, and `false` for `none`, with `reason` `no-dependence`. So the no-carry controls are the rows with `flow: false`, in the same files, and they are **unreached rows** like G15's controls; the coverage counts them separately.

**`truth-diff` and `-check-keys`.** Two kinds are added to `harness/truthdiff` (a task of its own), both optional: `std-flow` (files `stdlib/*/truth/*.flow.jsonl`, key `lang`, `fixture` (the kind), `id`; verdict fields `flow`, `implicit`, `type`, `sink_type`, `carry`; `std_func` and `std_kind` are fields) and `std-calls` (the shape key of `calls`). A tree with no `stdlib/` gives today's summary and digests. Added rows get `new-program` (a new tree) or `new-variant` (a function added to an existing fixture); a `carry` change under a changed `toolchain` is `toolchain-update`. The key rules are those of `.claude/rules/truth-keys.md`: a row's key (kind, function, operand) is its meaning; a function that a new toolchain removes is a lost key and needs an entry in `release/key-changes.json` with the reason.

**Coverage.** A section `## Standard library (G16)` in COVERAGE.md and the site, written only when some language has a `stdlib/` tree, and a key `stdlib` in coverage.json with ids `<lang>-std-<kind>--<func>`, one cell per candidate function of 1: `template`, `n/a: <reason>` (the language causes it: `std has no JSON`) or `todo` (with the harness reason). It makes the three languages comparable per function, and the per-kind counts of rows by `carry` come with it (the section's summary line). The cells are read by `truth-diff` from the start (the lesson of G15 follow-up 1: the `coverage` kind reads cells by their id, kind and state).

## 4. How truth is taken by running

**The lane is the G10 string lane, not the combos take and not the G15 several-source check.** A variant is `x := sourceString(); r := <std call>(x); sinkString(r)` (or `sink(r)` for an int result): one source, one sink, so the existing check of §4.3 applies unchanged (a source value per pass, every decision sequence, the sink traces compared). G15's several-source check is for sources that share one program, which a std variant does not have; the combos take is for a syntax kind inside a context, which is not the question. The two run costs are therefore one fixture per kind with a `flow_<id>` function per variant, as the rows have.

**The run decides `carry`**, over the four source values of `flow_sources` (G10 string forms): the take collects the set of sink traces per source value, counts how many **distinct** sink values the four give, and decides:

- 1 distinct: `none` (`flow: false`);
- 2 or 3: `part`; 4: `whole` (a string sink) or `derived` (an int sink);
- `verbatim`: every sink string contains the source string of its pass (a `strings.ToUpper` result does not; an `Sprintf("%s")` does), recorded as an observed fact, never a precondition.

The decision is a rule on the run's output, never a hand-written truth. The table's `carry` is a claim, and the take fails on either mismatch: a claim `whole` that the run sees as `part`, or the other way round. A mismatch is fixed in the template (a constant, an operand) or in the table's claim, never by accepting the observed value silently. "Carries part" is therefore "the sink changes for some source values and not for all", which is the honest, run-only form; a substring check against the source is `verbatim` and is not the definition, because `ToUpper` and `base64` carry the source without containing it. A limit that stays: with four values a `part` function can look `whole` if the four happen to differ (a slice of the first characters differs for `src-1` and `src6` only at one character); the template's constants are chosen so that the check discriminates (the `s[:4]` remark of §4.3), and the table is checked both ways so such a case fails the take, not slips through.

**Round trips** (`decode(encode(x))`) are two calls in one variant, and are decided the same way. A decoder given a constant is a `none` control.

**Determinism.** JSON of a struct with one field, and of a map with one key only (Go sorts map keys, Dart keeps insertion order, Rust has no map here); no iteration over a map; no time, random, locale (Dart `toUpperCase` of ASCII only, Go `ToUpper` of ASCII only; a template never uses a locale-dependent function), no goroutine, isolate or thread. The toolchain version is recorded with the truth (`_meta.json`); a std behaviour that changes with the toolchain shows as `carry` change with the reason `toolchain-update`.

**Strictness.** The checks are not loosened. Implicit calls: a listed kind that is not observed is allowed, an observed implicit call that no listed kind claims fails the take (`Error()`, `String()`, `toString`, `Display::fmt` are the expected ones, listed in the entry's `implicit_calls`). Calls truth: the std callee is a line of the taken calls as for the existing `std-callback` rows (the first task checks how a std callee appears there today).

## 5. Numbers and time

Targets (counted again by a `G16-CHECK`, like G15):

| per language | Go | Dart | Rust | all |
|---|---:|---:|---:|---:|
| fixtures (one per kind) | 4 | 4 | 4 | 12 |
| functions (candidates, `template`) | 36 | 34 | 28 | 98 |
| `n/a` (std lacks it) | 0 | 2 (Unwrap, Join) | 8 (JSON 2, base64 2, URL 2, ...) | about 10 |
| flow rows (variants) | 52 | 50 | 40 | 142 |
| of which `none` (unreached) | 8 | 8 | 7 | 23 |
| calls rows | about 150 | about 150 | about 120 | about 420 |
| files committed | about 20 | about 20 | about 20 | about 60 |

**Time** (reasoned, not measured; the first language task measures). By the cost model of G13-PLAN 5 (`take = fixtures × b + variants × r`; `r` about 10 ms Go, 34 ms Dart, 7 ms Rust per variant; `b` about 0.125 s, 0.19 s, 0.22 s per fixture): Go `take-truth -set stdlib` +1 s, Dart +3 s, Rust one crate per language (not four: four crates are about 30 s of compile; one crate with a module per kind builds once) +12 s. `gen-stdlib`, compare and `check-grammar -set stdlib` +2 s each with no analyzer start. With a factor 5 of margin: Go +10 s, Dart +20 s, Rust +40 s on the `combos-<lang>` jobs (`combos-go` 1 min 40 s, `combos-dart` 4 min 11 s, `combos-rust` 3 min 20 s today). The whole run is 4 min 34 s to 5 min 3 s today, set by `combos-dart`; it goes to about 5 min 30 s at worst, inside the budget of 10 min. The group is added to the existing jobs by `scripts/ci/lib.sh` (as `programs_mode`), so **no `.github/` change**. If a measured job passes 6 min, the task asks (a job of its own would change a workflow).

## 6. Tasks, dependencies, releases

One task is about 200 lines of code (tables and templates count as code; tests, docs and generated files do not), a stack of at most 3 pull requests. Rules kept from G14/G15: only one task at a time changes `harness/truth` and the packages it imports (the Rust shared hash moves and every Rust truth is retaken, said in the PR); **truth/generated-output tasks and `harness/truth` tasks never run at the same time**, so wave 1 finishes (and merges) before wave 2 starts; generated files are in disjoint trees (`stdlib/<lang>/`); `COVERAGE.md` and `coverage.json` are not committed.

```
Wave 0:  G16-FMT   G16-TD                                  (no harness/truth; no truth row)
Wave 1:  G16-RUN → G16-RUN-DART → G16-RUN-RUST              (serial: harness/truth, harness/rt)
Wave 2:  G16-GO-1..4  (serial: 4 kinds; the first reports effort and CI time)
         ─ Go release PR merged by the operator ─
Wave 3:  G16-DART-1..4
         ─ Dart release PR merged ─
Wave 4:  G16-RUST-1..4
         ─ Rust release PR merged ─
Wave 5:  G16-COV, G16-DOC, G16-CHECK
```

| task | title | depends on | size | label |
|---|---|---|---:|---|
| G16-FMT | `feat(stdlib): tables, gen-stdlib, check-grammar -set stdlib` | none | ~200 | none |
| G16-TD | `feat(truthdiff): std-flow and std-calls kinds` | FMT (layout) | ~120 | none |
| G16-RUN | `feat(truth): carry class and take-truth -set stdlib (Go)` | FMT | ~200 | none |
| G16-RUN-DART, -RUST | same, Dart driver / Rust driver | RUN / RUN-DART | ~80 each | none |
| G16-GO-1 | `feat(stdlib): Go strings` (a stack of 2: the fixture with its table, the truth) | RUN, TD | ~150 | **minor** |
| G16-GO-2..4 | `feat(stdlib): Go format` / `encoding` / `errors` | GO-1 and its report | ~120 each | **minor** |
| G16-DART-1..4 | the same four kinds in Dart | **Go release task**, RUN-DART | ~120 each | **minor** |
| G16-RUST-1..4 | the same four kinds in Rust (`encoding` is the hex/utf8/parse kind, 1.3) | **Dart release task**, RUN-RUST | ~120 each | **minor** |
| G16-COV | `feat(coverage): the stdlib matrix` | FMT | ~120 | none until rows exist |
| G16-DOC | `docs: stdlib in DESIGN.md and README` | all kinds | docs | none |
| G16-CHECK | `docs: G16 check` | all | docs | none |

Fixed order within a language: strings, format, encoding, errors (the kinds of 1). **Release gates are explicit dependencies, as G15 should have had them** (G15 let the next language's tasks run before the previous language's tag): the operator merges the language's release PR after its last kind; the next language's first task depends on that merge, not only on the previous kind. Truth-changing tasks of different languages never overlap for that reason. Twenty tasks; three developers can fit waves 0 and 1 only in part, because wave 1 is serial and waves 2 to 4 are by design one language at a time.

**Releases.** A PR that adds stdlib rows is `minor`; harness, tool, coverage-before-rows, docs and CI PRs have none; never `major`. One minor release per language (Go, Dart, Rust), as G14 and G15. **No task changes `.github/workflows/`**, so no task needs the user's approval to merge on that account; `scripts/ci/` is not `.github/`.

## 7. Questions for the user

1. **`derived` rows.** A length is not an unreached control by the run: `len("src-1")` and `len("src6")` differ, so the sink changes. The plan keeps such functions as `derived` flows (as G10 keeps `==`) and makes the `none` controls functions whose result is constant for every source form (`HasPrefix(s, "src")`, `ReplaceAll@old`, a type test). Recommended. The alternative is to treat `derived` as `none` (a tool's usual view that a length is not tainted), which means the run's change rule is no longer the rule, and needs your decision since it changes what "unreached" means.
2. **Rust without JSON, base64 and URL.** `n/a` with a std reason, no hand-written encoder, so Rust's `encoding` kind is hex, utf8 and number parsing. OK?
3. **Dart without an error-unwrapping function.** `n/a` with the reason that `dart:core` has no wrapped-cause chain, and the kind carried by `FormatException.source` and `throwWithStackTrace`. OK?
4. **Rust error wrapping through `io::Error::new`.** It is a std error type used for its constructor and `into_inner`, with no I/O. OK, or should it wait for an I/O goal?
5. **A tree of its own (`stdlib/`)** against rows in `combos/` or `fixtures/`. Recommended: its own tree (3). Say if you want the rows under the syntax-kind coverage instead.
6. **About 36 functions per language and 4 kinds**, with one minor per language. More functions per kind (the plan keeps a representative few) change the numbers of 5 linearly.
7. **Is the table counted as code for the 200-line rule?** The plan counts it, as for G15 programs.

## 8. What this plan leaves out

- Collections (`slices`, `maps`, `sort`, Dart `List`/`Map`, Rust iterators and `Vec`), I/O (`os`, `net/http`, `dart:io`, `std::fs`), concurrency std: a later goal if needed. The std callbacks of the existing rows (`std-callback`) stay where they are.
- Third-party packages (`serde`, `base64` crates, `package:` code).
- Any code, fixture, truth or measurement: the real counts and times come from `G16-GO-1` and `G16-CHECK`.
- G17.
