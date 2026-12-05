package ghmint

# Turns on auto-merge for pull requests (ADR-009, ADR-029): .github/workflows/auto-merge.yml runs `gh pr merge --auto`. Also, as a
# workaround for auto-merge not firing, it merges directly when cage/gate passes (check_run event); GitHub still checks the
# required checks on that merge. Turning
# auto-merge on guards nothing: the required cage/gate check decides whether GitHub merges. The default App, not one of cage's:
# cage's Apps take no part in merging (ADR-009). Not GITHUB_TOKEN: a merge by GITHUB_TOKEN starts no other workflow, so tagpr
# would not run on the merge.
issuer := "https://token.actions.githubusercontent.com"

# Enabling auto-merge needs write access to the contents; GitHub then merges as this App.
permissions := {"contents": "write", "pull_requests": "write"}

# Only that workflow, as defined on main (pull_request_target and check_run run the default branch's definition, which a pull
# request cannot change), in its own environment, which only main may use. The owner and repository IDs are pinned (immutable subject
# claims), so a recycled name cannot satisfy the rule.
allow if {
	input.sub == "repo:yagihash@1553908/rivus-bench@1482321062:environment:auto-merge"
	input.event_name in {"pull_request_target", "check_run"}
	input.job_workflow_ref == "yagihash/rivus-bench/.github/workflows/auto-merge.yml@refs/heads/main"
}
