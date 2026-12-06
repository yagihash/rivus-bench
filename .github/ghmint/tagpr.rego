package ghmint

# The token of the tagpr workflow (.github/workflows/tagpr.yml): it creates and updates the release pull request (branch
# tagpr-from-*, CHANGELOG.md, labels), and, when that pull request merges, the tag and the GitHub Release. The default App, not
# GITHUB_TOKEN: a pull request that GITHUB_TOKEN pushes starts its CI only after someone approves the run ("action_required"), and a
# tag that GITHUB_TOKEN pushes starts no other workflow.
issuer := "https://token.actions.githubusercontent.com"

# contents: the release branch, the tag and the GitHub Release. pull_requests: the release pull request and its labels.
permissions := {"contents": "write", "pull_requests": "write"}

# Only tagpr.yml as defined on main, run on main (push to main, or workflow_dispatch on main). The owner and repository IDs are
# pinned (immutable subject claims), so a recycled name cannot satisfy the rule. The sub alone would accept any workflow that runs
# on main, so job_workflow_ref narrows it to this file.
allow if {
	input.sub == "repo:yagihash@1553908/rivus-bench@1482321062:ref:refs/heads/main"
	input.job_workflow_ref == "yagihash/rivus-bench/.github/workflows/tagpr.yml@refs/heads/main"
	input.event_name in {"push", "workflow_dispatch"}
}
