# Row keys of the truth

A row's key does not change unless its meaning changes (docs/SPEC.md §5 "Row ids"). CI runs `harness truth-diff -check-keys` against the latest tag, and fails when a key of that tag is missing from the tree.

- **The meaning changed** when:
  - a flow or perf row's variant now tests another syntax or another path;
  - a calls row's callee is another function;
  - a fixture row is split or merged.

  Then the old key goes away and a new one comes.
- **The meaning did not change** when positions moved, the fixture text changed, or a verdict was corrected. The key stays, and the report says `verdict`. In these cases a removed key is a bug in the PR: fix the PR, and do not add an entry.
- **To add an entry** to `release/key-changes.json`, write `{"kind", "lang", "fixture", "pr", "reason"}`.
  - Add `"id"` for a single flow or perf row; with no `id`, the entry covers the whole fixture.
  - `kind` is the kind of the change (`flow`, `calls`, `cfg`, `coverage`, ...).
  - For `coverage`, the fixture is the part of the row id after `<lang>-`.
  - Keep old entries: they are the log.
- The PR body must say why the meaning changed. A reviewer rejects an entry that has no such reason.
