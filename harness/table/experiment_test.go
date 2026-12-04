package table

import (
	"reflect"
	"testing"
)

func TestExperiment(t *testing.T) {
	for _, c := range []struct {
		reason, flag string
		marked       bool
	}{
		{"experimental anonymous-methods: x", "anonymous-methods", true},
		{"experimental foo2: x", "foo2", true},
		{"experimental Foo: x", "", true},
		{"experimental anonymous-methods", "", true},
		{"experimental: x", "", true},
		{"experimentally fine", "", false},
		{"not syntax", "", false},
	} {
		if f, m := Experiment(c.reason); f != c.flag || m != c.marked {
			t.Errorf("%q: got %q %v", c.reason, f, m)
		}
	}
}

func TestExperiments(t *testing.T) {
	rows := []Row{row("A", "-", "n/a", "experimental b-flag: x"), row("B", "-", "n/a", "experimental a-flag: x"),
		row("C", "-", "n/a", "experimental a-flag: y"), row("D", "-", "todo", "experimental z: x")}
	if got, want := Experiments(rows), []string{"a-flag", "b-flag"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
