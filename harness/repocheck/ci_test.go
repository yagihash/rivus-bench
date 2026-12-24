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

// What ci.yml says of an edit of the title or the body only: textEdit is one, notTextEdit is anything else.
const (
	textEdit    = "github.event.action == 'edited' && github.event.changes.base.ref.from == ''"
	notTextEdit = "github.event.action != 'edited' || github.event.changes.base.ref.from != ''"
)

// textEditGaps reads a workflow's text and says what an edit of the title or the body only would do beyond nothing: a job that runs (it
// neither needs `changes`, which is skipped, nor has the condition itself), or a check named ci-ok that tested nothing.
func textEditGaps(workflow string) []string {
	_, jobsText, _ := strings.Cut(workflow, "\njobs:\n")
	var gaps []string
	for _, block := range regexp.MustCompile(`(?m)^  (?:[a-zA-Z0-9_-]+):\n(?:(?:    .*|\s*|  #.*)\n)*`).FindAllString(jobsText, -1) {
		job := ciJob.FindStringSubmatch(strings.SplitN(block, "\n", 2)[0])[1]
		if job == "ci-ok" {
			if !strings.Contains(block, "\n    name: ${{ "+textEdit+" && 'ci-ok (title or body edited)' || 'ci-ok' }}\n") {
				gaps = append(gaps, "ci-ok has no other name")
			}
			if !strings.Contains(block, "\n      - if: "+notTextEdit+"\n        uses: yagihash/actions/ci-ok@") {
				gaps = append(gaps, "the last step of ci-ok runs")
			}
			continue
		}
		var cond string
		if m := regexp.MustCompile(`(?m)^    if: (.*)$`).FindStringSubmatch(block); m != nil {
			cond = m[1]
		}
		if !strings.Contains(block, "\n    needs: changes\n") && cond != notTextEdit && !strings.HasSuffix(cond, " && ("+notTextEdit+")") {
			gaps = append(gaps, "job "+job+" runs")
		}
	}
	return gaps
}

// TestCITextEditRunsNothing: tagpr edits the body of its release pull request at nearly every push to main.
func TestCITextEditRunsNothing(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, ".github/workflows/ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(b)
	for _, g := range textEditGaps(workflow) {
		t.Error(g)
	}
	// It tells each of them when the condition is gone.
	want := []string{"job changes runs", "job release-main-ci runs", "ci-ok has no other name", "the last step of ci-ok runs"}
	if got := textEditGaps(strings.NewReplacer(textEdit, "false", notTextEdit, "true").Replace(workflow)); !slices.Equal(got, want) {
		t.Errorf("without the conditions: %q, want %q", got, want)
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
