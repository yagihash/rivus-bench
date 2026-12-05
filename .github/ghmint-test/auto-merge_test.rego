# Run: opa test .github/ghmint .github/ghmint-test (not in .github/ghmint/: ghmint validation treats every file there as a policy).
#
# Note: `opa test` loads every `package ghmint` file together, so `ghmint.allow` here is the union of all the policies in .github/ghmint/, not
# only auto-merge.rego. A deny test stays valid only while no other policy accepts those inputs; when one fails after a policy is added or
# changed, check that policy first.
package ghmint_test

import data.ghmint

sub := "repo:yagihash@1553908/rivus-bench@1482321062:environment:auto-merge"

pr_workflow := "yagihash/rivus-bench/.github/workflows/auto-merge.yml@refs/heads/main"

gate_workflow := "yagihash/rivus-bench/.github/workflows/auto-merge-on-gate.yml@refs/heads/main"

test_allow_pull_request_target if {
	ghmint.allow with input as {"sub": sub, "event_name": "pull_request_target", "job_workflow_ref": pr_workflow}
}

test_allow_check_run if {
	ghmint.allow with input as {"sub": sub, "event_name": "check_run", "job_workflow_ref": gate_workflow}
}

test_deny_other_event if {
	not ghmint.allow with input as {"sub": sub, "event_name": "push", "job_workflow_ref": pr_workflow}
}

test_deny_wrong_sub if {
	not ghmint.allow with input as {
		"sub": "repo:yagihash@1553908/rivus-bench@1482321062:environment:other",
		"event_name": "pull_request_target",
		"job_workflow_ref": pr_workflow,
	}
}

test_deny_wrong_workflow if {
	not ghmint.allow with input as {
		"sub": sub,
		"event_name": "pull_request_target",
		"job_workflow_ref": "yagihash/rivus-bench/.github/workflows/ci.yml@refs/heads/main",
	}
}

# Each event only from its own workflow file.
test_deny_event_workflow_mismatch if {
	not ghmint.allow with input as {"sub": sub, "event_name": "check_run", "job_workflow_ref": pr_workflow}
	not ghmint.allow with input as {"sub": sub, "event_name": "pull_request_target", "job_workflow_ref": gate_workflow}
}
