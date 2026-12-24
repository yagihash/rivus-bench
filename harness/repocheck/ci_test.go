package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	ciJob           = regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*(?:#.*)?$`)
	ciOutput        = regexp.MustCompile(`^      ([A-Za-z0-9_-]+):`)
	ciNeeds         = regexp.MustCompile(`^    needs: \[(.*)\]`)
	ciFilterOutputs = regexp.MustCompile(`^ +filter-outputs: (.*)$`)
)

// ciOKGaps reads a workflow's text and says what the ci-ok job does not watch: a job that is not in its `needs`, or a difference
// between its `filter-outputs` and the outputs of the `changes` job.
func ciOKGaps(workflow string) []string {
	_, jobsText, _ := strings.Cut(workflow, "\njobs:\n")
	var jobs, needs, outputs, filterOutputs []string
	job, inOutputs := "", false
	for _, line := range strings.Split(jobsText, "\n") {
		if m := ciJob.FindStringSubmatch(line); m != nil {
			job, inOutputs = m[1], false
			jobs = append(jobs, job)
			continue
		}
		if job == "changes" {
			if m := ciOutput.FindStringSubmatch(line); inOutputs && m != nil {
				outputs = append(outputs, m[1])
				continue
			}
			inOutputs = line == "    outputs:"
		}
		if job == "ci-ok" {
			if m := ciNeeds.FindStringSubmatch(line); m != nil {
				needs = strings.Split(strings.ReplaceAll(m[1], " ", ""), ",")
			}
			if m := ciFilterOutputs.FindStringSubmatch(line); m != nil {
				filterOutputs = strings.Fields(m[1])
			}
		}
	}
	if len(outputs) == 0 || len(needs) == 0 {
		return []string{"no outputs of changes or no needs of ci-ok found"}
	}
	var gaps []string
	for _, j := range jobs {
		if j != "ci-ok" && !slices.Contains(needs, j) {
			gaps = append(gaps, "job "+j+" is not in the needs of ci-ok")
		}
	}
	for _, o := range outputs {
		if !slices.Contains(filterOutputs, o) {
			gaps = append(gaps, "output "+o+" of changes is not in filter-outputs")
		}
	}
	for _, o := range filterOutputs {
		if !slices.Contains(outputs, o) {
			gaps = append(gaps, "filter-outputs "+o+" is not an output of changes")
		}
	}
	return gaps
}

// TestCIOKWatchesEveryJob: ci-ok is the one check a ruleset requires, so a job or filter output it does not name could fail unseen.
func TestCIOKWatchesEveryJob(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, ".github/workflows/ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range ciOKGaps(string(b)) {
		t.Error(g)
	}
}

// TestCIOKReleaseCondition: ci-ok requires release-main-ci's success exactly where that job runs, so the two conditions are the same line.
func TestCIOKReleaseCondition(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, ".github/workflows/ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var conds []string
	for _, line := range strings.Split(string(b), "\n") {
		if _, c, ok := strings.Cut(strings.TrimSpace(line), "if: "); ok && strings.Contains(c, "tagpr-from-") {
			conds = append(conds, c)
		}
	}
	if len(conds) != 2 || conds[0] != conds[1] {
		t.Errorf("the conditions of release-main-ci and of its ci-ok step = %q, want two equal ones", conds)
	}
}

func TestCIOKGaps(t *testing.T) {
	const workflow = `on: push
jobs:
  changes:
    outputs:
      a: ${{ x }}
      b: ${{ x }}
    steps: []
  a:
    needs: changes
  b:
    needs: changes
  ci-ok:
    needs: [changes, a]
    steps:
      - with:
          filter-outputs: a gone
`
	want := []string{
		"job b is not in the needs of ci-ok",
		"output b of changes is not in filter-outputs",
		"filter-outputs gone is not an output of changes",
	}
	if got := ciOKGaps(workflow); !slices.Equal(got, want) {
		t.Errorf("gaps = %q, want %q", got, want)
	}
}
