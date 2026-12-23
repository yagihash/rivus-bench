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
