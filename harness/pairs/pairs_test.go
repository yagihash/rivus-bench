package pairs

import (
	"reflect"
	"testing"
)

func TestShared(t *testing.T) {
	a, b := Pair{"f.go:1:1", "f.go:2:1"}, Pair{"f.go:3:1", "f.go:4:1"}
	rows := []Row{{"x--flow", a, true}, {"x--ctrl", a, false}, {"y--flow", b, true}, {"y--ctrl", Pair{"f.go:3:1", "f.go:9:1"}, false}}
	if got, want := Shared(rows), []string{"x--ctrl"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Shared = %v, want %v", got, want)
	}
	if Check(rows) == nil {
		t.Fatal("Check passed a shared pair")
	}
	if err := Check(rows[2:]); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestAxis(t *testing.T) {
	for r, want := range map[string]string{"other-field": "field", "overwritten": "overwrite", "dead-branch": "branch", "wrong-instance": "alloc", "other-request": "ctx", "other-call": "ctx", "other-element": "index", "other-receiver": "recv", "other-closure": "closure"} {
		if got, ok := Axis(r); !ok || got != want {
			t.Errorf("Axis(%s) = %q, %v", r, got, ok)
		}
	}
	if _, ok := Axis("sanitised"); ok {
		t.Error("sanitised has an axis")
	}
}
