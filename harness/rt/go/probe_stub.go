package rt

// P is the call probe (docs/DESIGN.md §2.3). This is a no-op placeholder so that
// generated fixtures, which call it, compile before the real probe (pull request
// "rt-probe", #10) is merged. That pull request defines P in calls.go; delete this
// file when merging it.
func P(id string) {}
