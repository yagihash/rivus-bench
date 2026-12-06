# Changelog

## [v0.2.0](https://github.com/yagihash/rivus-bench/compare/v0.1.0...v0.2.0) - 2026-12-06

### Features
- docs(flow): Rust meaning tables for async, Drop, unsafe, asm, macros, threads (combined stack of 00209) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/272
- feat(flow): Go meaning tables or flow reasons for the expression rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/301
- feat(flow): Dart meaning tables for assignment, calls and closures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/300
- feat(flow): Dart meaning tables for properties, collections and records by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/302
- feat(flow): Go meaning tables for the control-flow statement rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/303
- feat(flow): Go meaning tables or reasons for the other statement rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/304
- feat(flow): Dart flow for conditional, type tests, switch guard, throw, dot shorthands by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/306
- feat(flow): Dart flow reasons for literals, strings and identifiers by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/307
- feat(flow): Go meaning tables or flow reasons for the declaration rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/305
- feat(flow): Go meaning tables or flow reasons for the type rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/308
- feat(flow): Dart meaning tables for loops, jumps and return by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/311
- feat(flow): Dart meaning tables for switch, try and assert by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/312
- feat(flow): Dart meaning tables or flow reasons for the pattern rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/310
- feat(flow): Dart meaning tables or flow reasons for declaration and type rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/309
- feat(flow): Dart flow truth for blocks, declarations and empty statements by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/313
- feat(table): check-grammar --no-todo, on in CI for Go, Dart and Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/314
- feat(table): flow_same_as on same-path rows, checked by check-grammar by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/317
- feat(flow): Go and Dart same-path rows name their covering rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/320
- feat: name the covering rows of Rust same-path rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/321
- feat(table): same-path without flow_same_as fails check-grammar by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/323
- feat(table): fail no-value/same-path rows without a reason text by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/325
### Bug Fixes
- refactor(harness): small harness fixes from the Rust CI and truth reviews by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/298
### Other changes
- docs(flow): Rust meaning tables for the last todo rows (drops, cfg, const block) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/294
- chore(release): list unlabeled PRs in release notes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/296
- refactor(truth): one shared hash in _inputs.json and a one-per-line via list by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/295
- docs(flow): Rust meaning table follow-ups from the stage 8 reviews by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/297
- docs: check the stage 8 end conditions and re-measure the Rust CI time by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/299
- docs: measure the whole CI after the Go and Dart flow variants (G9) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/316
- docs: bring DESIGN.md and truth formats in line with the implementation by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/315
- docs: check the G9 end conditions and the first goal's end conditions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/318
- docs(flow): reason texts for Go and Dart rows without flow truth by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/322
- docs(flow): reason texts for the Rust LiteralExpression rows whose flow_reason has none by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/324

## [v0.1.0](https://github.com/yagihash/rivus-bench/commits/v0.1.0) - 2026-12-06

### Features
- docs(flow): Rust meaning tables for functions and parameters by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/261
- docs(flow): Rust meaning tables for structs, enums, unions and types by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/264
- docs(flow): Rust meaning tables for traits, impls and dyn Trait by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/268
- docs(flow): Rust meaning tables for generics, impl Trait and paths by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/271
- docs(flow): Rust meaning tables for closures and std callbacks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/273
- feat(truth): take-truth -timings: build/run time per fixture by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/277
- refactor(dart): fixtures import the runtime through package: by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/276
- feat(truth): take-truth -only takes the fixtures that match a glob by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/280
- feat(truth): input hash index and take-truth -skip-unchanged by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/281
- feat(truth): take-truth -verify-inputs; DESIGN.md §6 on the input hash by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/282
### Dependencies
- chore: check-actions-security を v0.3.0 に更新する by @yagihash in https://github.com/yagihash/rivus-bench/pull/22
