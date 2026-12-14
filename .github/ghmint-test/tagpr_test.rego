# Run: opa test .github/ghmint .github/ghmint-test (see auto-merge_test.rego for why the test is not in .github/ghmint/).
package ghmint_test

import data.ghmint

main_sub := "repo:yagihash@1553908/rivus-bench@1482321062:ref:refs/heads/main"

tagpr_workflow := "yagihash/rivus-bench/.github/workflows/tagpr.yml@refs/heads/main"

test_tagpr_allow_push if {
	ghmint.allow with input as {"sub": main_sub, "event_name": "push", "job_workflow_ref": tagpr_workflow}
}

test_tagpr_allow_workflow_dispatch if {
	ghmint.allow with input as {"sub": main_sub, "event_name": "workflow_dispatch", "job_workflow_ref": tagpr_workflow}
}

test_tagpr_deny_other_workflow_on_main if {
	not ghmint.allow with input as {
		"sub": main_sub,
		"event_name": "push",
		"job_workflow_ref": "yagihash/rivus-bench/.github/workflows/ci.yml@refs/heads/main",
	}
}

test_tagpr_deny_other_ref if {
	not ghmint.allow with input as {
		"sub": "repo:yagihash@1553908/rivus-bench@1482321062:ref:refs/heads/feature",
		"event_name": "push",
		"job_workflow_ref": "yagihash/rivus-bench/.github/workflows/tagpr.yml@refs/heads/feature",
	}
}

test_tagpr_deny_other_event if {
	not ghmint.allow with input as {"sub": main_sub, "event_name": "pull_request", "job_workflow_ref": tagpr_workflow}
}

test_tagpr_deny_recycled_repository if {
	not ghmint.allow with input as {
		"sub": "repo:yagihash@1553908/rivus-bench@9999999999:ref:refs/heads/main",
		"event_name": "push",
		"job_workflow_ref": tagpr_workflow,
	}
}

# A subject by name only (not the immutable one with the owner and repository IDs).
test_tagpr_deny_mutable_sub if {
	not ghmint.allow with input as {"sub": "repo:yagihash/rivus-bench:ref:refs/heads/main", "event_name": "push", "job_workflow_ref": tagpr_workflow}
}
