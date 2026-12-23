package testtool

import "testing"

func TestRequired(t *testing.T) {
	for _, c := range []struct {
		tool, ci, job string
		want          bool
	}{
		{"dart", "", "", false},
		{"cargo", "", "", false},
		{"dart", "true", "dart", true},
		{"dart", "true", "go", false},
		{"cargo", "true", "go", true},
		{"cargo", "true", "rust", true},
		{"git", "true", "", true},
	} {
		if got := required(c.tool, c.ci, c.job); got != c.want {
			t.Errorf("required(%q, %q, %q) = %v, want %v", c.tool, c.ci, c.job, got, c.want)
		}
	}
}

// ended records how Unavailable ended the test.
type ended struct {
	testing.TB
	how string
}

func (e *ended) Helper()               {}
func (e *ended) Skipf(string, ...any)  { e.how = "skip" }
func (e *ended) Fatalf(string, ...any) { e.how = "fail" }

func TestUnavailable(t *testing.T) {
	for ci, want := range map[string]string{"": "skip", "true": "fail"} {
		t.Setenv("CI", ci)
		e := &ended{}
		Unavailable(e, "go list: %v", "broken")
		if e.how != want {
			t.Errorf("CI=%q: %s, want %s", ci, e.how, want)
		}
	}
}
