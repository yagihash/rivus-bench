# G12 plan: how the truth changes between versions (row keys, the ID rule, `truth-diff`, versions)

Status: a plan, docs only. No template, fixture, truth, perf or code change. It decides what G12 builds, shows the numbers the tool would print for real tags, asks the user two questions (section 8) and splits the work into tasks (section 7). The operator reads and approves it, asks the questions, then queues the tasks.

Sources, as read when this was written:

- DESIGN.md §3 (truth format), §4 (meaning tables), §6 (CI, Rust shared input hash), §10 "G10 check" and "G11 check"; `docs/G10-PLAN.md`, `docs/G11-PLAN.md` (shape of this document), `docs/CI-TIME.md`.
- `harness/coverage` (`rows.go`: `RowInfo`, `ID`), `harness/cmd/harness/main.go`, `scripts/ci/*.sh`, `.github/workflows/{ci,tagpr,pages}.yml`, `.tagpr`, `.github/release.yml`.
- **The survey of section 3 was run on the tags `v0.1.0`, `v0.2.0`, `v0.3.0`, `v0.3.1`, `v0.4.0`, `v0.5.0`** (`git archive <tag> truth perf`, and `harness coverage -o` of the current harness on the full tree of each tag), with a throwaway script, not committed. Every number below comes from it.
- goals.md is not in the repository; the G12 conditions are read as the task text lists them.

## 0. Summary of the decisions

| point | decision |
|---|---|
| what a user needs | for two refs: which rows were added, removed, **moved** (same row, other position), had their **verdict** changed, or had other **fields** changed; and why |
| row keys | `flow`: `(lang, fixture, id)`. `calls`: the **shape** `(lang, fixture, callee name, implicit, kind, via, via_entry, via_syntax)` plus the **rank** by position among equal shapes; the exact key `(lang, fixture, site, callee, implicit, stmt)` is the row's identity at one ref. `cfg`: `(lang, fixture, scope, func name)` plus rank. `_bodiless_ctors.json`: `(fixture, kind, name, type)`. `perf`: `(lang, shape, size dir, id)`. coverage: `RowInfo.id` (`<lang>-<kind>--<variant>`). Details in section 1 |
| position-only change | pairing by shape and rank: reported as **moved**, never as removed + added; no new field in any row (section 1.6 is a question only if you want ids on calls/cfg: not asked, recommended no) |
| the ID rule | "a row's key does not change unless its meaning changes", checked by `harness truth-diff -check-keys` against the **latest tag**, with a reviewed allow list `release/key-changes.json`; one entry is needed for the survey (the Dart `catchclauseparameter` split of v0.3.0) |
| the tool | `harness truth-diff -old <ref> -new <ref> [-format json\|md]`, new package `harness/truthdiff`, Go stdlib + `git` + `harness/coverage`; `harness/truth` is not touched, so **the Rust shared hash does not change** |
| reasons | a mix: structure (automatic) → the PR that touched the file (merge commit title, optional `Truth-Reason:` trailer) → a reviewed override file `release/reasons.json`; unknown is printed as `unknown`, never an error |
| versions | **a question** (section 4, section 8). Recommended: keep semver from tagpr, but make "truth changed ⇒ at least minor" a tool check, and print a digest of each kind of truth in the release body |
| release body | a new workflow `release-notes.yml` on `release: published` (needs your approval); without approval: `scripts/release-notes.sh <tag>` run by the operator after each release |
| CI time | +5 to +10 s in the `go` job, which is not the longest job: the whole run stays about 3 min 35 s (section 6) |
| tasks | 13: CORE, CLI, four kinds (CALLS, CFG, LISTS, COVERAGE), REASON, MD, KEYS, RELEASE-SCRIPT, RELEASE-WF, DOC, CHECK; VERSION is conditional on the answer (section 7) |

## 1. Row keys

### 1.1 What every kind of truth is, and what the survey says about keys

The truth is `truth/<lang>/<fixture>.{flow,calls,cfg}.jsonl`, `truth/dart/_bodiless_ctors.json`, `truth/<lang>/_meta.json`, `truth/rust/_inputs.json` and `*.inputs` (Rust hashes), and `perf/<lang>/<shape>/<size>/{flow.jsonl,meta.json}`. The coverage table is **not committed** (`COVERAGE.md` and `coverage.json` are built by `harness coverage`); it is a kind of truth for this plan too (rows, their state, flow and string state), and the survey built it from each tag's tree with the **current** harness: that works for all of v0.2.0 to v0.5.0, in about 0.1 s per tree.

The survey checked, on all six tags, that the exact keys below are **unique** within a tree: no duplicate flow `(fixture, id)`, calls `(fixture, site, callee, implicit, stmt)`, cfg `(fixture, scope, func)`, bodiless `(fixture, kind, name, type)` or perf `(program, id)`.

| kind | row | exact key (identity at one ref) | position in the key? | compared fields (everything but the key) |
|---|---|---|---|---|
| flow | one `(source, sink)` pair per variant function | `lang`, `fixture`, `id` | **no** (`source` and `sink` are fields) | `flow`, `implicit`, `type` (absent = `int`), `sink_type`, `func`, `source`, `sink` |
| calls | one `(site, callee, implicit, stmt)` | `lang`, `fixture`, `site`, `callee`, `implicit`, `stmt` | **yes**: `site`, `stmt`, and `callee` (`<pos> <name>`) | `kind`, `via`, `via_entry`, `via_syntax`, `order`, `modes`, `derived` |
| cfg | one line per fixture run (`scope: run`) and one per called function (`scope: func`) | `lang`, `fixture`, `scope`, `func` (`<pos> <name>`) | **yes**: `func` | `runs` (the set of `(marks, end)`; `d` is for debugging and is not compared), `activations`, `choices`, `modes`, `order` |
| bodiless list | one constructor declaration | `fixture`, `kind`, `name`, `type` | **no**: `line` and `col` are fields | `line`, `col` |
| `_meta.json` | one per language | `lang` | no | every key (`toolchain`, `lang_version`, `flow_sources`, ...) |
| perf flow | one `(source, sink)` of a generated program | `lang`, `shape`, `size` (the directory: `n3`, `n12`, `n12-p3`), `id` (`<lane>-<source id>-<sink id>`) | no | as flow (`source` and `sink` are positions in generated files) |
| perf meta | one per program | `lang`, `shape`, `size` | no | `counts`, `toolchain`, `lang_version`, `per_file`, ... |
| coverage | one row of the table | `id` = `<lang>-<kind>--<variant>` normalised (the fixture id; `RowInfo.ID`) | no | `state`, `na_kind`, `reason`, `flow`, `string`, `arch`, `category`, `source`, `fixture(s)` (`truth` is the list of files and is not compared) |

Not rows, and left out of the diff: `truth/rust/_inputs.json` and `*.inputs` (hashes of the inputs; a change there is a harness change, and its effect on the truth, if any, shows in the rows), `grammar/<lang>/kinds.txt` and `operators.txt` (a kind that appears or disappears shows as a coverage row), `fixtures/` (sources of the programs: a change there shows as moved or changed truth rows), the `d` and `choices` debugging fields.

**Format changes are not row changes.** A field that is new in the format, with a value the old format implies, is counted once per kind, not per row: an absent flow `type` is `int` (DESIGN.md §3 says so for the G10 re-count), so the 1721 rows that v0.3.0 gave `"type":"int"` are one line in the report ("new field `type` on 1721 rows, value `int`"), not 1721 changes.

### 1.2 `flow`: the `id` is the key; `source` and `sink` moving is "moved"

A flow row has an `id` that the meaning table gives (`if-then`, `ctrl-1`, `int-0-1`). It names the meaning, not a place. A change of `source` or `sink` alone, with every other field equal, is **moved**. A change of `flow`, `implicit`, `type` or `sink_type` is **verdict changed** (with the old and new values). A change of `func` only is **fields changed**.

This is what the survey found: in v0.2.0 → v0.3.0 **888 rows moved** (the fixture bodies were rewritten for the string helpers), in v0.3.1 → v0.4.0 **8** (the fresh-process rows added lines above them), and in neither a row was removed.

### 1.3 `calls`: shape and rank

A calls row has no `id`, and every position-bearing part of it (`site`, `stmt`, the position in `callee`) shifts when a template adds a line above it. So two keys:

- the **exact key** `(lang, fixture, site, callee, implicit, stmt)` (the row's definition in DESIGN.md §3: "one line per distinct (site, callee, implicit, stmt)");
- the **shape** `(lang, fixture, callee name, implicit, kind, via, via_entry, via_syntax, stmt present?)` where `callee name` is the callee id **without** its position (`g`, `T.String`, `func-lit`) and `stmt present?` is whether the row has a `stmt`.

The algorithm, per `(lang, fixture)`:

1. Rows whose exact key is in both refs are **unchanged** (or **fields changed** when `kind`/`derived`/... differ).
2. Of the rest, group old rows and new rows by shape; sort each group by `(site line, site col, callee line, callee col)` as numbers (not as strings). If a shape has **the same number** of old and new rows, pair them **by rank**: each pair is **moved** (and also **fields changed** if other fields differ). Rows are never paired by position distance.
3. If the counts differ, no pairing is made: the shape's surplus is **added** or **removed**, and the report marks the group `ambiguous` (an insertion in the middle of a group cannot be told from a move plus an addition without more information).

A template fix that only inserts lines gives equal counts for every shape, so it is all "moved". This is also how a **removed + added** that is really a change of callee is kept honest: a callee name that changes is a different shape. The survey found no calls row removed or moved in any hop, so rank pairing has had nothing to do on real data yet; G12-CALLS tests it on synthetic trees, and the bodiless list of v0.3.1 → v0.4.0 (section 1.5) is the real case of a position-only move.

### 1.4 `cfg`: function name and rank

The key's position is in `func`. The **name** is not unique in a fixture (the survey: 30 places where one fixture has two `func` lines with the same name, function literals, `range-body`), so as for calls: exact key first; then the leftovers by `(scope, name)` group, sorted by position, paired by rank when the counts are equal. A pair with equal `runs` is **moved**; with different `runs` it is **verdict changed** with a count of runs added and removed (a run is `(marks, end)`; the marks are numbers the template assigns, so they do not move with positions). The one `run` line per fixture has the entry function as `func`.

### 1.5 The lists, `_meta.json`, perf and the coverage table

- **`_bodiless_ctors.json`**: key `(fixture, kind, name, type)`; a change of `line` or `col` only is **moved**. Survey, v0.3.1 → v0.4.0: 3 removed and 5 added by the exact key `(fixture, kind, line, col, name)`, but by the key above **0 removed, 2 added** (the lazy-init rows) and the rest moved. This is the case that shows why the position must not be in the key.
- **`_meta.json`**: one record per language; a change is **fields changed**, and it sets the *toolchain* context of the report: if `toolchain` or `lang_version` differ, the report says so in its first lines, and any change in that language that is not an addition is a candidate for the reason `toolchain-update` (section 3). The survey saw no `_meta.json` change in v0.2.0 → v0.5.0 (v0.5.0 has go1.27.4, Dart 3.14.1, rustc 1.100.0).
- **perf**: flow rows as flow (`id` is `<lane>-<source>-<sink>`, unique in a program; positions are in generated files, so a change of the generator's layout is all "moved"); a program (the directory) that is new or gone is **added** or **removed** as one line with its row count, and `meta.json` fields (`counts`, `toolchain`) are compared as fields.
- **coverage**: the rows of `harness coverage` of each ref, keyed by `id`. The tool builds both with the **current** code (`coverage.RenderJSON(root)` on each tree extracted from git). If a ref's tree cannot be read by the current harness (an old tree whose templates the current code rejects), the tool prints a warning for the coverage section and still prints the rest; it never fails the diff for it. Changes: state `todo → template` (a row done), `flow`, `string` (`todo` → `yes`), `reason`.

### 1.6 What is not proposed: ids on calls and cfg rows

An explicit `id` on calls and cfg rows would make section 1.3 and 1.4 unnecessary, but it adds a field to about 3700 committed rows (`truth/*/*.calls.jsonl`, `*.cfg.jsonl`), needs a generator for the ids (the template has no name for a call site), and would have to be kept stable by a rule as strong as this one. The shape-and-rank scheme needs no change to any row, and the survey shows no calls or cfg key lost in four hops. **Recommended: do not add ids**; the plan flags every `ambiguous` group so that the cost of this choice is visible, and G12-CHECK counts them. If the count is large, a later goal can propose ids.

## 2. The ID rule

### 2.1 The wording for DESIGN.md

To go into DESIGN.md §3 (new subsection "Row keys") by G12-DOC:

> **Row keys are stable.** Every row of the truth has a key (the table above; for calls and cfg rows the position-free shape and the rank among equal shapes). **A row's key does not change unless its meaning changes.** Its positions, the text of its fixture, its verdict (when the verdict was wrong) and the other fields may change; its `id` (flow, perf), its fixture id and its callee names do not. When a template or meaning table changes what a row *tests*, the row gets a new key and the old one is removed, and the removal is listed in `release/key-changes.json` with the reason. `harness truth-diff -check-keys` fails when a key that the latest tag has is absent from the tree and not in that list.

What counts as "the meaning changed": a flow row whose variant now tests another syntax or another path (not a fix of a verdict), a calls row whose callee is another function, a fixture row that is split or merged. A verdict that was wrong (`adjacentstrings` `joined`, `implicit: false → true`, #328) is **not** a meaning change: the key stays and the report says "verdict changed" with the reason `template-fix`.

### 2.2 How a test enforces it

`harness truth-diff -check-keys -old <ref> -new <ref> [-allow release/key-changes.json]` prints the removed keys (after moved pairing: a moved row is not removed) and exits 1 when there is one that no entry of the allow list covers. CI runs it with `-old` = the **latest tag** and `-new` = the checked-out tree, in `scripts/ci/go.sh` (a language-independent check on committed files; all three languages' truth is committed).

- **Getting the latest tag in CI** without a workflow change: the checkout has depth 1 and no tags, so `scripts/ci/lib.sh` gets a `latest_tag` function: `git ls-remote --tags --refs origin 'v*' | sort -V | tail -1`, then `git fetch --depth=1 origin "refs/tags/$tag:refs/tags/$tag"`. The tool reads only trees (`git archive`), so a depth-1 fetch of the tag is enough. If the repository's checkout has no credentials for `git fetch` (the checkouts use `persist-credentials: false`; whether anonymous fetch works depends on the repository being public), the first task finds out and reports; the fallback is `fetch-tags: true` on the `go` job's checkout in `ci.yml`, a workflow change that needs your approval.
- **The allow list: `release/key-changes.json`** (a new directory `release/` at the repository root, outside `truth/`, `fixtures/` and `perf/` so that no generator touches it and the stray-entry checks do not see it). A JSON array, hand-written and reviewed like a template; an entry is `{"kind":"cfg","lang":"dart","fixture":"catchclauseparameter","pr":386,"reason":"the row was split into catchclauseparameter--stack-trace and --value"}`; `kind` is one of the kinds of section 1; a missing `id` means the whole fixture, a `"id"` names one flow or perf row. An entry that matches nothing is ignored. Entries are **kept** (they are the log of key changes; deleting one would make `-check-keys` fail for an old `-old`), so the list grows by at most the number of intended key changes, which the survey puts at one in five hops.
- **The reviewer's side**: `.claude/rules/truth-keys.md` (G12-KEYS) tells developers and reviewers that a PR that adds an entry must say in its body why the *meaning* changed, and that a removal that is not a meaning change is a bug in the PR.
- **Why "the latest tag" and not "main before the PR"**: a key added and removed within one release cycle was never in a release, so no user's baseline has it; the rule protects what users pinned. After each release the baseline moves on by itself.

### 2.3 The survey: did the rule already hold?

`v0.1.0 → v0.2.0 → v0.3.0 → v0.3.1 → v0.4.0 → v0.5.0`, keys as in section 1 (positions not in them), with absent `type` read as `int`:

| hop | flow keys removed | calls keys removed | cfg keys removed | bodiless removed | coverage rows removed | other |
|---|---:|---:|---:|---:|---:|---|
| v0.1.0 → v0.2.0 | 0 | 0 | 0 | (no list yet) | not surveyed | 21 flow rows moved, 686 flow rows added |
| v0.2.0 → v0.3.0 | 0 | 0 | **2** (Dart `catchclauseparameter`) | (list new: 403 added) | **1** (`dart-catchclauseparameter`) | 888 flow rows moved, 1 verdict changed, 1505 rows added |
| v0.3.0 → v0.3.1 | 0 | 0 | 0 | 0 | 0 | no truth row changed |
| v0.3.1 → v0.4.0 | 0 | 0 | 0 | 0 (3 by the position key) | 0 | 8 moved, 14 added |
| v0.4.0 → v0.5.0 | 0 | 0 | 0 | 0 | 0 | 116 calls rows added; `perf/` new |

**One key changed in five hops, and it is a legitimate split.** In v0.3.0 the Dart row `CatchClauseParameter` (one fixture `catchclauseparameter`, whose truth was two cfg lines and no flow or calls rows) got two variants, `--stack-trace` and `--value`, with their own flow rows (the follow-up rows #386, G10 check "`CatchClauseParameter#stack-trace` and `#value`"). The old row said "the parameter takes the thrown value (and the stack trace, which carries none); the path is that of CatchClause": its meaning was split in two, so by the rule the old key goes and the two new ones come, and it needs an entry in `release/key-changes.json`. So the rule **already held** for flow, calls, bodiless, perf and `_meta.json` in every hop, and held for cfg and coverage but for this one split, which was made before the rule existed. No flow `id` ever changed, even when 888 rows moved. The tool is what keeps it so.

## 3. The diff tool: `harness truth-diff`

### 3.1 CLI

```
harness truth-diff -old <ref> -new <ref> [-root .] [-format json|md] [-o file]
                   [-kinds flow,calls,cfg,lists,perf,coverage] [-lang go,dart,rust]
                   [-reasons release/reasons.json]
harness truth-diff -check-keys -old <ref> -new <ref> [-allow release/key-changes.json]
harness truth-diff -digest -new <ref>
```

`<ref>` is anything `git` resolves (tag, SHA, branch) or `WORKTREE` for the files on disk (the new side of a CI check, and of a developer's local run). The tool reads the trees with `git ls-tree -r -z` and `git cat-file --batch` (for `truth/` and `perf/`), and extracts the full tree with `git archive` into `os.MkdirTemp` only for the coverage section (`archive/tar`). Go standard library, `os/exec` for `git`, and `harness/coverage` for the coverage rows; no other dependency. The rows are read as generic JSON objects (`map[string]any`, numbers as `json.Number`), not the typed structs of `harness/truth`, so a tag with an older format reads without a migration and `harness/truth` is not imported.

**Output, JSON** (for machines; `-format json`; keys sorted, deterministic, a schema number): `{"schema":1,"old":"v0.4.0","new":"v0.5.0","toolchains":{...},"summary":[...],"changes":[...]}`; each change is `{"kind":"calls","lang":"dart","fixture":"...","key":"...","class":"added|removed|moved|verdict|fields","fields":{"flow":[true,false]},"reason":"method-change","pr":407,"ambiguous":false}`. Rows of one fixture and class are **grouped** (`"count"`, `"keys"` listing the keys) so that 888 moved rows are about 400 lines, not 888 objects.

**Output, Markdown** (for people; `-format md`): a header with the refs and toolchains, one summary table (kind × class counts, with the reason classes), then one section per kind with the changes grouped by reason, each group a count and the first rows (a long list in a `<details>` block so the release body stays short). The check task of G12 writes the Markdown for v0.2.0 → v0.5.0 and reads it.

### 3.2 Change classes

| class | meaning | is a "verdict"? |
|---|---|---|
| `added` | the key is in new, not in old | no |
| `removed` | the key is in old, not in new, after pairing | no |
| `moved` | the same key (or the paired shape and rank), with only positions (`source`, `sink`, `site`, `stmt`, `callee` position, `func` position, `line`, `col`) different | no |
| `verdict` | a flow row's `flow`, `implicit`, `type` or `sink_type`; a cfg line's `runs`; a coverage row's `state`, `flow`, `string`; a calls row has no verdict field | yes |
| `fields` | any other compared field differs (`kind`, `derived`, `func`, a perf `counts`, `_meta.json`, coverage `reason`) | no |

### 3.3 Reason classes, and how the reason is obtained

Classes: `new-syntax` (rows of a fixture or coverage row that did not exist), `new-variant` (flow rows added to a fixture that existed: string variants, controls), `new-program` (a perf program or shape), `template-fix` (a verdict or field changed under the same key, to correct wrong truth), `method-change` (the way the truth is taken or derived changed: `derived: static` calls, fresh-process flows, a new field), `toolchain-update` (`_meta.json` of the language changed `toolchain` or `lang_version`), `positions` (moved only), and `unknown`.

How the tool decides, in this order (the first that applies wins):

1. **Structure, automatic and needing no PR**: `moved` ⇒ `positions`. An added row in a fixture, coverage row or program absent from old ⇒ `new-syntax` (truth, coverage) or `new-program` (perf). An added flow row in a fixture that is in old ⇒ `new-variant`. An added calls or cfg row with a field the old format has no value for (`derived`) ⇒ `method-change`. A `verdict` or `fields` change in a language whose `_meta.json` changed `toolchain` or `lang_version` ⇒ `toolchain-update`.
2. **The PR that last touched the file.** `git log --first-parent --format='%H%x00%s%x00%b' old..new -- <path>` gives the merge commits that changed the file; GitHub puts the PR title in the body of its merge commit (`Merge pull request #407 from ...` followed by `feat(dart): call rows for bodiless constructors, derived statically`, as the repository's merge commits do). The Conventional Commits prefix maps: `fix` ⇒ `template-fix`; `feat` with no structural class ⇒ `method-change`; a `Truth-Reason: <class>` **trailer** on any commit of the PR (the tool reads `git log <merge>^1..<merge>^2`) overrides the mapping, so a developer can name the class when the title cannot (`Truth-Reason: toolchain-update`). The PR number is printed with every group.
3. **`release/reasons.json`**, reviewed like the allow list, overrides everything: `[{"pr":407,"class":"method-change"}, {"kind":"flow","lang":"dart","fixture":"adjacentstrings","id":"joined","class":"template-fix"}]`. It is the way to fix a wrong or `unknown` reason after the fact (a release's notes can be regenerated with it).
4. **Unknown.** If nothing above applies the class is `unknown` and the group prints the PR numbers and titles that touched the file (`unknown (#321 chore: ...)`). `unknown` is **not** an error for the tool; the release script prints the count of `unknown` rows at the top so the operator can add a line to `reasons.json` and regenerate.

PR **labels** (the `feature`/`bugfix` of `.github/release.yml`) are not used: they are not in `git`, and the tool reads `git` only and works offline. They stay what they are, the sections of the changelog.

### 3.4 What the tool prints for v0.4.0 → v0.5.0

Computed by the survey (the program does not exist yet; the numbers are what G12-CHECK must reproduce):

```
# Truth changes: v0.4.0 -> v0.5.0
Toolchains: unchanged (go1.27.4, Dart 3.14.1 (stable), rustc 1.100.0 (0ef1bc386 2026-11-09))
Totals: +1604 rows, -0, moved 0, verdict changed 0, fields changed 0; new programs 42

| area            | added | removed | moved | verdict | fields | reason         |
|-----------------|------:|--------:|------:|--------:|-------:|----------------|
| flow            |     0 |       0 |     0 |       0 |      0 |                |
| calls           |   116 |       0 |     0 |       0 |      0 | method-change  |
| cfg             |     0 |       0 |     0 |       0 |      0 |                |
| bodiless list   |     0 |       0 |     0 |       0 |      0 |                |
| coverage rows   |     0 |       0 |     0 |       0 |      0 |                |
| perf flow       |  1488 |       0 |     0 |       0 |      0 | new-program    |
| perf programs   |    42 |       0 |     0 |       0 |      0 | new-program    |

## calls (116 added, method-change, #407 "feat(dart): call rows for bodiless constructors, derived statically")
dart: 116 rows in 48 fixtures, all `derived: static` (95 explicit, 21 implicit `super-ctor`)
  assignmentexpression--compound  fixture.dart:40:12 -> fixture.dart:9:3 Box
  ...

## perf flow (1488 added, new-program, the PRs of G11)
go 496, dart 496, rust 496 (14 programs per language: callsites, chain, closure, dispatch, nest, scc at n3 and n12, chain and dispatch at n12-p3)
  dart: callsites 60, chain 132, closure 60, dispatch 108, nest 68, scc 68
```

Every other area is empty, which is itself the answer a user with a ratchet baseline needs: **no existing row changed; 116 Dart calls rows are new (an int-row count does not change, the calls ratchet may need to account for them); the `perf/` rows are a new area**. (The 116 are the figure in the task; the 1488 and 42 are the committed `perf/` of v0.5.0.)

### 3.5 Cross-check: v0.2.0 → v0.3.0 against DESIGN.md "G10 check"

The survey's result for the int rows (a row with `type` absent or `int`), per DESIGN.md "G10 check" condition 2, which the tool must reproduce:

| | Go | Dart | Rust |
|---|---:|---:|---:|
| int rows added | **27** (of which 26 implicit) | **73** (of which 68 implicit) | 57 (of which 27 implicit; DESIGN.md does not record Rust) |
| int rows removed | **0** | **0** | 0 |
| int rows with a verdict change | 0 | **1** (`adjacentstrings` `joined`, `implicit` false → true) | 0 |
| string rows added | 365 | 458 | 525 |

This equals the DESIGN.md figures: Go +27 (442 to 469), Dart +73 (602 to 675), none removed, `adjacentstrings` `joined` the one verdict change. The rest of the report for this pair:

```
# Truth changes: v0.2.0 -> v0.3.0
Toolchains: unchanged
flow:     +1505 (go 392, dart 531, rust 582)   removed 0   moved 888 [positions]   verdict 1 [template-fix]
          new field `type` on 1721 existing rows, value `int` (not counted as changes)
calls:    +8 (rust)
cfg:      +29, -2 (dart catchclauseparameter: the row was split; in release/key-changes.json)
bodiless: new list, 403 rows (dart) [method-change]
coverage: +11 rows, -1 (dart-catchclauseparameter), 608 changed (605 `string`, 92 `reason`, 1 `flow`)
```

(The calls +8 and coverage figures are the survey's; the reasons are what steps 1 and 2 of section 3.3 give.) The one `removed` is the only entry `-check-keys` needs for the five tags.

## 4. Versions: the question

Today's interim rule: **a tag that changes the truth is minor, any other tag is patch; the semver comes from tagpr** (labels `minor`/`major` on the PRs). The survey supports it: v0.3.0 (truth changed) and v0.4.0, v0.5.0 (truth changed) are minor, v0.3.1 (truth byte-identical to v0.3.0) is a patch. Options:

| option | what | pros | cons |
|---|---|---|---|
| **A. Keep the interim rule** | semver from tagpr, minor if the truth changed | nothing to build; tags and the changelog stay as they are; users already pin `v0.x.y` | the rule rests on labels, so a release can be a patch by mistake; the number says nothing about *which* truth changed |
| **B. A plus a check and a digest (recommended)** | as A, but (1) `truth-diff` on the release PR must be empty for a patch (a CI check on the release PR: fails if the diff is not empty and the version is a patch), and (2) the release body prints a **digest** per kind (`flow`, `calls`, `cfg`, `lists`, `perf`, `coverage`: a SHA-256 of the rows without positions) | a patch is *proved* truth-free; a user compares two digests to know "my baseline kind is untouched" without reading the diff; nothing new to number or keep in a file (the digest is computed, not committed, so parallel PRs do not conflict) | one more thing to explain; the digests are printed, not authoritative, unless the user keeps them |
| C. A date version (`v2026.12.07`) | CalVer | no judgement | tagpr does not do it (it is semver), so the release flow is replaced; loses the minor/patch signal; breaks the continuity of `v0.x` |
| D. A truth counter beside semver | a number `truth_version` in a committed file, bumped when the truth changes | one number that says "same truth" | every truth PR bumps it: merge conflicts between parallel developers; needs a rule to bump it; a digest says the same without conflicts |
| E. Semver by the user's ratchet (major = a row removed or a verdict changed, minor = rows added only, patch = nothing) | version tells the ratchet effect | the exact signal a ratchet user needs | truth fixes are frequent (`fix:`); this would be major often; `major` is the user's to give; tagpr cannot compute it from the diff |

**Recommendation: B.** It keeps what exists (tagpr, `v0.x.y`) and turns the interim rule into a check; the digests give a user the "has anything I depend on changed" answer that C and D try to give by number. The cost is the task G12-VERSION (section 7), which is queued only on your answer. If the answer is A, G12-VERSION is dropped and the rest does not change.

## 5. The diff in the release body, and pinning

### 5.1 Getting the Markdown into the GitHub release

tagpr makes the release (`.tagpr`: `release = true`); its body is GitHub's generated notes from `.github/release.yml` (categories by label). tagpr has no setting that I could verify, from this sandbox, for adding a body of our own, and its release PR body is its own, so the diff cannot be put there with certainty. Two ways, both after the release exists:

1. **A workflow, `.github/workflows/release-notes.yml` (needs your approval, as every change under `.github/`; recommended).** Trigger `release: types: [published]` (a release made with the GitHub App token that `tagpr.yml` mints starts workflows, unlike the `GITHUB_TOKEN`; the comment in `tagpr.yml` says the same of tags). One job, `contents: write`, `actions/checkout` with `fetch-depth: 0` (tags and `git log` for the reasons), `actions/setup-go`, then `scripts/release-notes.sh "$GITHUB_REF_NAME"` (below). It uses the job's own `GITHUB_TOKEN` (`gh release edit` needs only `contents: write`), so `.github/ghmint/` is **not** changed. The step appends to the body; it does not replace the generated notes, and a marker comment `<!-- truth-diff -->` makes it idempotent (rerun replaces the block). It is outside the PR CI time.
2. **A script and no workflow, with no approval: `scripts/release-notes.sh <tag>`** (G12-RELEASE-SCRIPT): finds the previous tag (`git describe --tags --abbrev=0 <tag>^`), runs `harness truth-diff -old <prev> -new <tag> -format md`, and either prints it or, with `--publish`, runs `gh release edit <tag> --notes-file -` after appending to the current body. The operator runs it once per release. It is also what the workflow runs, so the script is the part that is tested.

Not recommended: a committed `TRUTH-CHANGES.md` kept up to date on main (every truth PR would change it, parallel PRs would conflict, and the rule "generated files are never merged by hand" would make each rebase a regeneration), and putting it into `pages.yml`'s site (the Pages checkout is depth 1 and has no tags; not a release body anyway).

### 5.2 README: pinning by tag or by SHA

G12-DOC adds a section "Using a version" to README.md. The text it should contain, in this order:

- The unit of use is a tag: `v0.5.0`. `git clone --branch v0.5.0 --depth 1 https://github.com/yagihash/rivus-bench`, or the archive `https://github.com/yagihash/rivus-bench/archive/refs/tags/v0.5.0.tar.gz`. As a submodule: `git submodule add ... bench && git -C bench checkout v0.5.0`.
- By SHA (a commit between tags, for a fix not yet released): `git -C bench checkout <40-hex-sha>`, or `.../archive/<sha>.tar.gz`. A SHA never moves; a branch (`main`) does, so do not pin `main`. A tag does not move either (releases are not re-tagged).
- What to read: `truth/<lang>/` (rows), `perf/` (scale programs), `truth/<lang>/_meta.json` (the toolchain the truth was taken with).
- How to see what changed between two pins: the release body of the newer tag has the report; or locally `go run ./harness/cmd/harness truth-diff -old v0.4.0 -new v0.5.0` (needs Go and git, no network) for any two refs; `-format json` for a script. How to read the classes (section 3.2) and what `moved` means for a ratchet: it is the same row, so the baseline only re-keys positions.
- The version rule (the user's answer of section 8).

## 6. CI time

Today about 3 min 35 s for the whole run; the longest job is Dart (about 2 min 50 s), the `go` job is about 2 min 10 s (CI-TIME.md "The whole CI after the string variants"); the budget is 10 min. The estimates below are estimates, as in DESIGN.md §6; G12-CHECK measures them.

| new step (in `scripts/ci/go.sh`, a language-independent check) | estimate |
|---|---:|
| `go test ./harness/truthdiff` (synthetic trees in `testdata`, no git history needed; one test builds a tiny git repository in `os.MkdirTemp`) | 2 to 4 s |
| latest tag: `git ls-remote` + `git fetch --depth=1` of one tag | 1 to 2 s |
| `truth-diff -check-keys -old <tag> -new WORKTREE`: `git cat-file --batch` of about 2600 truth + perf files of the tag (10 MB, 0.3 s to extract with `git archive`), parse and pair about 14000 rows | 1 to 2 s |
| coverage rows of both trees (`harness coverage` is about 0.1 s per tree; extraction of the full tag tree about 0.5 s) | about 1 s |
| **total in the `go` job** | **+5 to +10 s** |

The `go` job (about 2 min 10 s, 2 min 20 s with the new step) is not the longest job, so the whole run stays about **3 min 35 s**. **No change to the workflow's structure, no `fresh_process` row** (the PR-time check reads committed files; it takes no truth). The release workflow runs once per release and is outside the PR run. If the tag fetch needs credentials (section 2.2), `fetch-tags` on the `go` checkout adds about 1 s.

## 7. Task list

One task = one change of about 200 code lines (tests, docs and generated files not counted); one PR per task. **No task changes `harness/truth`** (the package, or a package it imports): the new code is `harness/truthdiff` (imported only by `harness/cmd/harness`), `scripts/`, `release/` and docs, and `harness/coverage` is imported but not changed, so the Rust shared input hash `truth/rust/_inputs.json` does not change and **none of these tasks needs to run alone**. The kind tasks each own one file (`calls.go`, `cfg.go`, `lists.go`, `coverage.go`, `reason.go`, `md.go`) and register themselves in an `init()` (`kinds` registry in `truthdiff.go`), so they do not conflict in a shared list. Every task that changes rows, formats or the tool users run is `feat:` (the benchmark's data is its product); a task that only writes prose is `docs:`; the closing check is `docs:`.

```
G12-CORE
  ├─ G12-CLI ─────────────────────────────┐
  ├─ G12-CALLS ──┐                        │
  ├─ G12-CFG ────┼─ G12-KEYS ─────────────┼─ G12-DOC ─┐
  ├─ G12-LISTS ──┤                        │           │
  ├─ G12-COVERAGE┘                        │           │
  ├─ G12-REASON ──┬─ G12-RELEASE-SCRIPT ──┴─ G12-RELEASE-WF
  └─ G12-MD ──────┘                                    │
                  G12-VERSION (conditional) ───────────┴─ G12-CHECK
```

| task | title | depends on | size |
|---|---|---|---|
| G12-CORE | `feat(truthdiff): the tree reader, the row model and the flow diff` | none | ~200 |
| G12-CLI | `feat(truthdiff): harness truth-diff command and JSON output` | CORE | ~120 |
| G12-CALLS | `feat(truthdiff): calls rows, paired by shape and rank` | CORE | ~120 |
| G12-CFG | `feat(truthdiff): cfg lines, paired by function name and rank` | CORE | ~120 |
| G12-LISTS | `feat(truthdiff): the bodiless list, _meta.json and the perf programs` | CORE | ~150 |
| G12-COVERAGE | `feat(truthdiff): the coverage table rows` | CORE | ~100 |
| G12-REASON | `feat(truthdiff): reason classes from structure, PR titles, trailers and reasons.json` | CORE | ~200 |
| G12-MD | `feat(truthdiff): Markdown output` | CORE | ~150 |
| G12-KEYS | `feat(truthdiff): the ID rule check (-check-keys), the allow list and its CI step` | CLI, CALLS, CFG, LISTS, COVERAGE | ~120 |
| G12-RELEASE-SCRIPT | `feat: scripts/release-notes.sh, the truth-diff of a tag for its release body` | CLI, MD, REASON | ~60 |
| G12-RELEASE-WF | `ci(release): append the truth-diff to the GitHub release` (**needs the user's approval**) | RELEASE-SCRIPT | ~40 |
| G12-VERSION | `feat(truthdiff): digests and the release-PR version check` (**only if the user chooses B**) | CLI, KEYS | ~150 |
| G12-DOC | `docs: row keys, the ID rule and truth-diff in DESIGN.md; pinning in README` | KEYS, RELEASE-SCRIPT | docs |
| G12-CHECK | `docs: G12 check` | all (VERSION and RELEASE-WF if built) | docs |

### Task bodies

**G12-CORE.** Create `harness/truthdiff` (stdlib only). `tree.go`: `type Tree interface { Files(prefixes ...string) ([]File, error) }` with two implementations, `GitTree{ref}` (`git ls-tree -r -z <ref> -- truth perf` and one `git cat-file --batch` for the contents) and `DirTree{root}` (the files on disk; `WORKTREE`, and the tests). `model.go`: the generic `Row` (`Kind`, `Lang`, `Fixture`, `Key` (exact), `Shape` (position-free, section 1), `Rank`, `Fields map[string]any`), the `Change` (`Class`: added, removed, moved, verdict, fields; `Old`, `New` field values; `Reason`; `Ambiguous`) and the `Kind` registry (`Register(Kind{Name, Read func(Tree) ([]Row, error), Pair func(old, new []Row) []Change, PositionFields []string, VerdictFields []string})`). `flow.go`: reads `truth/*/*.flow.jsonl`, key `(lang, fixture, id)`, `type` absent = `int` (a format change counted once per kind, section 1.1), `source`/`sink` are position fields. `Diff(old, new Tree, kinds []string) ([]Change, error)`. Tests, on `DirTree`s built in the test from small literal files: added, removed, moved (only `source`/`sink`), verdict (`implicit`), `type` default, a duplicate key is an error, and **a test that reads `truth/` of the repository itself twice and reports no change** (determinism). Does not touch `harness/truth` and does not import it (a test asserts it with `go list -deps`, like `TestRustTakeGoFilesAreListed`); does not add a command (G12-CLI).

**G12-CLI.** In `harness/cmd/harness` (`truthdiff.go`, like `scale.go`), the command `truth-diff` with the flags of section 3.1 (`-old`, `-new`, `-root`, `-format json`, `-o`, `-kinds`, `-lang`; `-format md` and `-check-keys`, `-digest`, `-reasons` are accepted by the flag set and answer "not implemented yet" until their tasks land). `ref` is a git ref or `WORKTREE`. `truthdiff.WriteJSON`: the deterministic JSON of section 3.1 (sorted keys, grouped by `(kind, lang, fixture, class, reason)`, a `schema` number and the summary). Exit 0 on success whatever the changes, 2 on a usage error, 1 on an I/O or parse error. Tests: the CLI refusals (no `-old`, an unknown ref, an unknown kind), the JSON of two small trees against a golden string, the order is the same on two runs. The summary table's kinds list comes from the registry, so the tasks that add kinds need not touch this file.

**G12-CALLS.** `calls.go`: reads `truth/*/*.calls.jsonl`; exact key `(lang, fixture, site, callee, implicit, stmt)`; `Shape` as section 1.3 (the callee id without its position: the part after the first space; `stmt present?`); the pairing of section 1.3: exact keys first, then equal-count shapes paired by rank over numerically sorted positions (a `ParsePos(file:line:col)` helper, `ParseCallee("fixture.dart:9:3 Box")`), unequal counts → added/removed with `Ambiguous: true`. Compared fields: `kind`, `via`, `via_entry`, `via_syntax`, `order`, `modes`, `derived`. Tests: a template that inserts three lines (all moved, none added or removed), a changed callee name (removed + added), a shape that gains a row in the middle (ambiguous, added), 30 same-name rows paired by rank, and the real pair `v0.4.0 → v0.5.0` when the tags are present (skip otherwise): 116 added, `derived: static`, 0 moved. Only `calls.go` and its test.

**G12-CFG.** `cfg.go`: reads `truth/*/*.cfg.jsonl`; exact key `(lang, fixture, scope, func)`; shape `(scope, name)` and rank as section 1.4; the function literals and `range-body` ids repeat names, so rank is needed; a pair with equal run sets (`(marks, end)`, `d` ignored) is moved, else verdict with the counts of runs added and removed; fields `activations`, `choices`, `modes`, `order` compared. Tests: moved function, two func-lits where one is inserted before the other (ambiguous), `runs` changed by one run (verdict, +1 −0), `d` changed only (no change), and the real `v0.2.0 → v0.3.0`: 29 added and 2 removed (the Dart `catchclauseparameter` lines).

**G12-LISTS.** `lists.go`: (a) `truth/dart/_bodiless_ctors.json` (a JSON array; key `(fixture, kind, name, type)`; `line` and `col` are position fields; the file may be absent in an old tree, then every row is `added`); (b) `truth/<lang>/_meta.json` (one record per language, key `lang`; any key change is `fields`; the tool also exposes `Toolchains(tree)` for the report's header and for the `toolchain-update` rule of G12-REASON); (c) `perf/<lang>/<shape>/<size>/flow.jsonl` (flow rows with the key `(lang, shape, size, id)`, reusing G12-CORE's flow reader) and `meta.json` (key `(lang, shape, size)`, fields compared, a program that exists on one side only is one `added`/`removed` change with its row count). Tests: the survey's v0.3.1 → v0.4.0 list (0 removed, 2 added, the rest moved), a changed `toolchain`, a new program with its row count, and v0.5.0 vs v0.4.0: 42 programs and 1488 rows added.

**G12-COVERAGE.** `coverage.go`: `RowsOf(tree)` extracts the tree to `os.MkdirTemp` (for `GitTree`; `DirTree` uses its root), calls `coverage.RenderJSON(root)` and flattens the objects that have `kind`, `state` and `id`; key `id`; compared fields as section 1.1; a tree the harness cannot read gives one `Warning` (not an error) and no rows, and the other kinds are unaffected. Tests: `harness/coverage/testdata` as the tree, a state change `todo → template`, a removed and an added row, the warning path with a broken tree, and (skipped when the tags are absent) `v0.2.0 → v0.3.0`: 1 removed (`dart-catchclauseparameter`), 11 added, 608 changed. Imports `harness/coverage` and does not change it.

**G12-REASON.** `reason.go`: `Classify(changes, tree context)` sets `Change.Reason` and `PR` by the order of section 3.3: (1) structure (the rules there; `Toolchains(tree)` from G12-LISTS is read through an interface so this task does not depend on it); (2) the PR: `git log --first-parent --format=%H%x00%s%x00%b <old>..<new> -- <path>` per truth path, the PR number and title from a `Merge pull request #N` subject and its body, the type from the Conventional Commits prefix, a `Truth-Reason:` trailer read from the PR's commits (`<merge>^1..<merge>^2`); (3) `release/reasons.json` (`-reasons`); (4) `unknown`. A `GitLog` interface so the tests use a literal list. Tests: each rule; the order of precedence (reasons.json over trailer over title over structure's fallback); a squash-merged commit with no `Merge pull request` (then no PR number, the commit subject's type); a path no PR touched (unknown). Adds `.claude/rules/truth-reason.md` (a short rule: put `Truth-Reason:` on a commit when the title does not say why).

**G12-MD.** `md.go`: `WriteMarkdown(w, report)` as section 3.1: the header with refs and toolchains, the summary table (kinds × classes, with the reasons column), one section per kind grouped by reason, at most 10 rows per group then `<details>` for the rest, the `ambiguous` groups marked, the "new field" lines of section 1.1, and the `unknown` count in the header. Golden tests on a literal report: the empty report prints "no truth change" and nothing else; the v0.4.0 → v0.5.0 report of section 3.4 as a golden file (`testdata`); a 888-row group stays short. No git, no I/O.

**G12-KEYS.** `keys.go` and the `-check-keys`/`-allow` flags: removed keys after pairing (calls and cfg: a shape whose new count is below the old count counts as a removal of the surplus), minus the entries of `release/key-changes.json` (section 2.2), exit 1 with the list; create `release/key-changes.json` with the one `catchclauseparameter` entry (kind `cfg` and kind `coverage`, `pr` 386), `.claude/rules/truth-keys.md` (what counts as "the meaning changed", how to add an entry), `latest_tag` in `scripts/ci/lib.sh` and a `group "Check the row keys"` in `scripts/ci/go.sh` (`go run ./harness/cmd/harness truth-diff -check-keys -old "$(latest_tag)" -new WORKTREE -allow release/key-changes.json`). Tests: a removed key fails, an allowed one passes, a moved row passes, an unknown entry is ignored, and v0.2.0 → v0.5.0 passes with the entry (skipped when tags are absent). The step must handle "no tag yet" (a fork): it skips with a message. Reports in the PR whether the depth-1 tag fetch works in CI and, if not, asks the user to approve `fetch-tags` in `ci.yml` (a question).

**G12-RELEASE-SCRIPT.** `scripts/release-notes.sh <tag> [--publish]`: previous tag by `git describe --tags --abbrev=0 "<tag>^"`, `go run ./harness/cmd/harness truth-diff -old <prev> -new <tag> -format md -reasons release/reasons.json`, prints it; with `--publish`, `gh release view <tag> --json body`, replaces the block between `<!-- truth-diff -->` markers (or appends it), `gh release edit <tag> --notes-file -`. A test (`scripts/ci/release-notes_test.sh`, like `rust-mode_test.sh`) runs it on a temporary git repository with two tags and a stub `gh`. Does not change `.github/`.

**G12-RELEASE-WF.** (**Needs the user's approval**: a change under `.github/workflows/`.) `.github/workflows/release-notes.yml` as section 5.1: `release: published`, `contents: write`, checkout with `fetch-depth: 0` and `persist-credentials: false`, setup-go, `scripts/release-notes.sh "$GITHUB_REF_NAME" --publish` with `GH_TOKEN: ${{ github.token }}`; pinned actions as the other workflows; `jactionlint` clean (the repository's `jactionlint.yaml`). The PR says in `## Testing` that the workflow can only be tried by a release.

**G12-VERSION.** (**Only if the user answers B.**) `-digest`: per kind, the SHA-256 of the sorted position-free rows (key, verdict fields) of a ref, printed as a table and as JSON (and by `release-notes.sh` into the body). A check on the release PR: in `scripts/ci/go.sh`, when `$GITHUB_EVENT_PATH` says the PR's head ref starts with `tagpr-from-`, parse the version from its title, compare with the latest tag, and fail if the version is a patch while `truth-diff -old <tag> -new WORKTREE` has changes (a release PR is the only place the rule applies; every other PR passes). Tests with a literal event file. No workflow change. Needs the form of tagpr's release PR title: the task reads it from the open release PR (`gh pr list --search 'head:tagpr-from-'`) and writes it in the PR.

**G12-DOC.** DESIGN.md: a subsection "Row keys" in §3 (the table of section 1.1, the wording of section 2.1 verbatim, the allow list), a section "Truth changes between versions" (the CLI, classes, reasons, how the release body is made), the repository layout of §5 (`release/`), and the pointers to this plan; README.md: "Using a version" (section 5.2) and the answer on versions; `docs/SCALE.md` and the repository layout if `perf/` changed. Prose only: `docs:`.

**G12-CHECK.** The closing task, like the G10 and G11 checks: on main with everything merged, run `truth-diff` for `v0.1.0 → v0.2.0 → v0.3.0 → v0.3.1 → v0.4.0 → v0.5.0` and `v0.5.0 → main`, in JSON and Markdown; compare with sections 2.3, 3.4 and 3.5 (key survey, the v0.4.0 → v0.5.0 report, the int-row counts Go +27 and Dart +73, the one verdict change); run `-check-keys` for `v0.2.0 → main`; count the `ambiguous` groups and the `unknown` reasons (and say whether ids on calls and cfg rows are worth proposing); measure the CI time of the new step on main's run and the release script on a real or dry run; record each condition of goals.md §3 (G12) with its evidence in DESIGN.md ("G12 check"). Docs only, plus any number found wrong as a follow-up item, not fixed here.

## 8. Questions for the user

1. **The version scheme (section 4).** Keep the interim rule as it is (A), or keep it and make it checked and add per-kind digests in the release body (B, **recommended**), or number versions another way (CalVer C, a truth counter D, ratchet semver E)? G12-VERSION is queued only for B.
2. **The release body (section 5.1).** May a new workflow `.github/workflows/release-notes.yml` be added (**recommended**; it uses the job's `GITHUB_TOKEN`, no change under `.github/ghmint/`)? If not, the operator runs `scripts/release-notes.sh <tag> --publish` after each release and G12-RELEASE-WF is dropped.

Not asked, decided here and open to your veto: no `id` field on calls and cfg rows (section 1.6); the allow list is kept for ever, not cleared at each release (section 2.2); labels are not a source of reasons (section 3.3); coverage rows are compared by running the current harness on each tree (section 1.5).

## 9. What this plan leaves out

- The toolchain hint of `check-scale` (on hold, as the task says).
- Any change to the content of an existing truth row, or any new field in a row format (section 1.6 says why none is needed).
- The Rust inputs (`*.inputs`, `_inputs.json`) as rows.
- A comparison of *fixtures* (source text); a fixture change shows only through the truth it moves.
