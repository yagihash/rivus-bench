package ghmint

# Turns on auto-merge for pull requests (ADR-009, ADR-029): `gh pr merge --auto`. The policy accepts two paths, each only from its
# own workflow file on main: .github/workflows/auto-merge.yml on pull_request_target, and .github/workflows/auto-merge-on-gate.yml
# on check_run (the workaround for auto-merge not firing: it merges directly when cage/gate passes; GitHub still checks the
# required checks on that merge). Turning auto-merge on guards nothing: the required cage/gate check decides whether GitHub
# merges. The default App, not one of cage's: cage's Apps take no part in merging (ADR-009). Not GITHUB_TOKEN: a merge by
# GITHUB_TOKEN starts no other workflow, so tagpr would not run on the merge.
issuer := "https://token.actions.githubusercontent.com"

# Enabling auto-merge needs write access to the contents; GitHub then merges as this App. A pull request that changes
# .github/workflows/ needs the workflows permission as well: without it, auto-merge cannot be enabled on such a pull request.
permissions := {"contents": "write", "pull_requests": "write", "workflows": "write"}

# Only those workflows, as defined on main (pull_request_target and check_run run the default branch's definition, which a pull
# request cannot change), in its own environment, which only main may use. The owner and repository IDs are pinned (immutable subject
# claims), so a recycled name cannot satisfy the rule.
allow if {
	input.sub == "repo:yagihash@1553908/rivus-bench@1482321062:environment:auto-merge"
	some event, workflow in allowed_workflows
	input.event_name == event
	input.job_workflow_ref == workflow
}

# Each event only from its own workflow file (auto-merge-on-gate.yml is the check_run workaround, split off because a
# check_run run of auto-merge.yml ended in startup_failure).
allowed_workflows := {
	"pull_request_target": "yagihash/rivus-bench/.github/workflows/auto-merge.yml@refs/heads/main",
	"check_run": "yagihash/rivus-bench/.github/workflows/auto-merge-on-gate.yml@refs/heads/main",
}
