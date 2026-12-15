# Why the truth changed

`harness truth-diff` gives each truth change a reason class (docs/SPEC.md §6 "Versions and truth changes"). Without help, it takes the class from the PR title's Conventional Commits prefix: `fix` becomes `template-fix`, and `feat` becomes `method-change`.

- When the title does not say why the truth changed, add a `Truth-Reason: <class>` trailer to a commit of the PR. The class is one of `new-syntax`, `new-variant`, `new-program`, `template-fix`, `method-change`, `toolchain-update`, `positions`.
- To fix a wrong or `unknown` reason after the merge, add an entry to `release/reasons.json`, which is reviewed like code. The release notes can then be generated again.
- Put the trailer in a commit message, not only in the PR body. A squash merge keeps the commit messages but drops the body's trailer lines, unless they are in the squash message. truth-diff reads every `Truth-Reason:` line of a squash commit's message (or of every commit of a merged PR) and uses the first one whose class exists. An unknown class is skipped, not an error.
- Put the trailer on its own line, at the start of a line (`Truth-Reason: <class>`), in the last paragraph of a commit message.
- A PR that is rebase-merged keeps its commits on main one by one. Only the commit that touches the truth path is read, so put the trailer on that commit.
