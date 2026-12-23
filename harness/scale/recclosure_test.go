package scale

import (
	"go/format"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func recProgram(t *testing.T, lang string, o Options) map[string]string {
	t.Helper()
	o.Lang, o.Shape, o.Root = lang, "recclosure", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
		if strings.HasSuffix(s.Name, ".go") {
			if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
				t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
			}
		}
	}
	for _, f := range p.Flows {
		checkAt(t, files, f.Source, "source")
		checkAt(t, files, f.Sink, "sink")
	}
	return files
}

// TestRecclosureRows: sink i is reached by source 2i and its control is source 2i+1, whatever -fields is.
func TestRecclosureRows(t *testing.T) {
	var got []Reach
	var ctl []bool
	for _, r := range shape(t, "recclosure").Rows(3, "int") {
		got = append(got, Reach{Src: r.SrcID, Sink: r.SinkID})
		ctl = append(ctl, !r.Flow)
	}
	want := []Reach{{Src: 0, Sink: 0}, {Src: 2, Sink: 1}, {Src: 4, Sink: 2}, {Src: 1, Sink: 0}, {Src: 3, Sink: 1}, {Src: 5, Sink: 2}}
	if !slices.Equal(got, want) || !slices.Equal(ctl, []bool{false, false, false, true, true, true}) {
		t.Errorf("rows %v control %v", got, ctl)
	}
}

// TestRecclosureForm: in each language, read makes the closure and stores it in the argument before the recursive call, on every
// path, the closure holds the values read from the receiver, and the recursion takes a new object each time.
func TestRecclosureForm(t *testing.T) {
	o := Options{N: 3, Types: "int", Knobs: KnobSet{"fields": 2}}
	for lang, c := range map[string]struct {
		file string
		want []string
	}{
		"go": {"u0000.go", []string{`func (n *Node0) read(other *Node0, left int) int {
	a0 := n.a0
	a1 := n.a1
	nx := n.next
	other.later = func() {
		other.a0 = a0
		other.a1 = a1
		n.next = nx
	}
	if left > 0 {
		other.read(&Node0{}, left-1)
	}
	return a0
}`, "n.next = m\n\tsink(0, n.read(n, 2))"}},
		"dart": {"u0000.dart", []string{`  int read(Node0 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      this.next = nx;
    };
    if (left > 0) {
      other.read(Node0(), left - 1);
    }
    return a0;
  }`, "n.next = m;\n  sink(0, n.read(n, 2));"}},
		"rust": {"u0000.rs", []string{`    fn read(this: &Rc<RefCell<Node0>>, other: &Rc<RefCell<Node0>>, left: i64) -> i64 {
        let a0 = this.borrow().a0;
        let a1 = this.borrow().a1;
        let nx = this.borrow().next.clone();
        let to = Rc::clone(other);
        let me = Rc::clone(this);
        other.borrow_mut().later = Some(Box::new(move || {
            to.borrow_mut().a0 = a0;
            to.borrow_mut().a1 = a1;
            me.borrow_mut().next = nx.clone();
        }));
        if left > 0 {
            Node0::read(other, &Rc::new(RefCell::new(Node0::default())), left - 1);
        }
        a0
    }`, "n.borrow_mut().next = Some(Rc::clone(&m));\n    sink(0, Node0::read(&n, &n, 2));"}},
	} {
		files := recProgram(t, lang, o)
		for _, w := range c.want {
			if !strings.Contains(files[c.file], w) {
				t.Errorf("%s: %s does not have %q:\n%s", lang, c.file, w, files[c.file])
			}
		}
	}
}

// TestRecclosureFields: -fields is 1 to 256 and 4 by default, and the lower end of the other shapes that take it stays 2.
func TestRecclosureFields(t *testing.T) {
	for _, c := range []struct {
		shape  string
		fields int
		ok     bool
	}{
		{"recclosure", 0, false}, {"recclosure", 1, true}, {"recclosure", 256, true}, {"recclosure", 257, false},
		{"wide", 1, false}, {"ctxscc", 1, false},
	} {
		o := Options{Lang: "go", Shape: c.shape, N: 3, Knobs: KnobSet{"fields": c.fields}}
		if err := o.Validate(); (err == nil) != c.ok {
			t.Errorf("%s -fields %d: %v", c.shape, c.fields, err)
		}
	}
	if got := (Options{Shape: "recclosure", N: 3}).knob("fields"); got != 4 {
		t.Errorf("default %d", got)
	}
	if got := (Options{Shape: "wide", N: 3}).knob("fields"); got != 8 {
		t.Errorf("default of wide %d", got)
	}
	if got := MinKnobs("recclosure")["fields"]; got != 1 {
		t.Errorf("n3-min has -fields %d", got)
	}
}

// TestRecclosureProductCap: -n times -fields is at most 400000, which the default -fields meets at -n 100000; wide has no such cap.
func TestRecclosureProductCap(t *testing.T) {
	for _, c := range []struct {
		shape  string
		n      int
		knobs  KnobSet
		refuse string
	}{
		{"recclosure", MaxN, nil, ""},
		{"recclosure", 50000, KnobSet{"fields": 8}, ""},
		{"recclosure", 50001, KnobSet{"fields": 8}, "-n times -fields is 400008, at most 400000"},
		{"recclosure", MaxN, KnobSet{"fields": 5}, "-n times -fields is 500000, at most 400000"},
		{"wide", MaxN, KnobSet{"fields": 5}, ""},
	} {
		err := (Options{Lang: "go", Shape: c.shape, N: c.n, Knobs: c.knobs}).Validate()
		if c.refuse == "" && err != nil || c.refuse != "" && (err == nil || !strings.Contains(err.Error(), c.refuse)) {
			t.Errorf("%s -n %d %v: error %v, want %q", c.shape, c.n, c.knobs, err, c.refuse)
		}
	}
}

// TestRecclosureBuilds: the sizes that are not committed build and pass the check: both lanes split over files with one field and
// with many.
func TestRecclosureBuilds(t *testing.T) {
	for _, lang := range []string{"go", "dart", "rust"} {
		t.Run(lang, func(t *testing.T) {
			switch lang {
			case "go":
				needGo(t)
			case "dart":
				testtool.Need(t, "dart")
			case "rust":
				rustEnvOK(t)
			}
			for _, f := range []int{1, 40} {
				p, err := Generate(Options{Lang: lang, Shape: "recclosure", N: 7, PerFile: 3, Knobs: KnobSet{"fields": f}, Root: repoRoot(t)})
				if err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				if err := WriteDir(dir, p); err != nil {
					t.Fatal(err)
				}
				if err := CheckDir(dir); err != nil {
					t.Errorf("-fields %d: %v", f, err)
				}
			}
		})
	}
}
