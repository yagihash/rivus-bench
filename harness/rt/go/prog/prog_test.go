package prog

import (
	"reflect"
	"testing"
)

func TestPass(t *testing.T) {
	f := func() {
		a, b := SourceAt("a"), SourceAt("b")
		if a > 0 {
			SinkAt("k", 1)
		}
		SinkAt("k2", b)
		SinkStringAt("s", SourceStringAt("a"))
	}
	o, err := Run(map[string]func(){"s1": f}, []string{"b", "a"}, []int{-1, 6})
	if err != nil {
		t.Fatal(err)
	}
	// source a takes the pass value; b is its own constant 20 (the second of the sorted ids)
	got := o.Flows["s1"]["a"]
	want := [][]PassRun{
		{{Seq: []bool{}, Sinks: []SinkRec{{"k2", "20"}, {"s", "src-1"}}}},
		{{Seq: []bool{}, Sinks: []SinkRec{{"k", "1"}, {"k2", "20"}, {"s", "src6"}}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	if b := o.Flows["s1"]["b"]; b[0][0].Sinks[1].Val != "-1" || b[1][0].Sinks[1].Val != "6" || b[0][0].Sinks[2].Val != "src10" {
		t.Fatalf("%+v", b)
	}
}

func TestDecisions(t *testing.T) {
	o, err := Run(map[string]func(){"s": func() {}}, []string{"a"}, []int{1})
	if err != nil || len(o.Flows["s"]["a"][0]) != 1 {
		t.Fatal(err, o)
	}
}

func TestPick(t *testing.T) {
	all := map[string]func(){"a": func() {}, "b": func() {}, "c": func() {}}
	for names, want := range map[string]int{"": 3, "b": 1, "a,c": 2} {
		if got, err := Pick(all, names); err != nil || len(got) != want {
			t.Errorf("Pick(%q): %d scenarios, %v", names, len(got), err)
		}
	}
	if _, err := Pick(all, "a,x"); err == nil {
		t.Error("a name that is no scenario must be an error")
	}
}
