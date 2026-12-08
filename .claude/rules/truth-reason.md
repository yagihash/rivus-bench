# Why the truth changed

`harness truth-diff` gives each truth change a reason class (docs/SPEC.md §6 "Versions and truth changes"). Without help, it takes the class from the PR title's Conventional Commits prefix: `fix` becomes `template-fix`, and `feat` becomes `method-change`.

- When the title does not say why the truth changed, add a `Truth-Reason: <class>` trailer to a commit of the PR. The class is one of `new-syntax`, `new-variant`, `new-program`, `template-fix`, `method-change`, `toolchain-update`, `positions`.
- To fix a wrong or `unknown` reason after the merge, add an entry to `release/reasons.json`, which is reviewed like code. The release notes can then be generated again.
