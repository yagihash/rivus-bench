package truth

import "testing"

// The combos set puts a representative's body inside a context: a closure, a method, another file (`ext`). The kinds read the line of the
// site, so the body is classified wherever the context puts it; a closure called through a parameter, or one of another file, is explicit.
func TestResolveRustFilesContexts(t *testing.T) {
	main := "use ext::apply;\nfn ctx(f: impl Fn(i32) -> i32, x: i32) -> i32 {\n    f(x)\n}\nstruct S { a: i32 }\nimpl S {\n    fn m(&self, b: i32) -> i32 {\n        let r = self.a + b;\n        println!(\"{}\", r);\n        r\n    }\n}\nfn v() {\n    let g = |x: i32| {\n        let w = W;\n        x\n    };\n    for y in make() {\n        y;\n    }\n    ctx(g, 1);\n    ctx(|x| x, 1);\n}\n"
	ext := "pub fn apply() {\n    let h = |x: i32| {\n        let w = W;\n        x\n    };\n    h(1);\n    (|x: i32| x)(2);\n}\n"
	srcs := map[string][]byte{"fixture.rs": []byte(main), "ext.rs": []byte(ext)}
	for _, c := range []struct {
		name  string
		e     Edge
		kinds []string
		kind  string // "" for an explicit call
	}{
		{"closure called through a parameter", Edge{Line: 3, Col: 5, Callee: "fixture.rs:14:13 closure"}, nil, ""},
		{"closure of another file called through its variable", Edge{File: "ext.rs", Line: 6, Col: 5, Callee: "ext.rs:2:13 closure"}, nil, ""},
		{"closure called through a parameter, from another file's definition", Edge{Line: 3, Col: 5, Callee: "ext.rs:2:13 closure"}, nil, ""},
		{"closure called where it is written", Edge{File: "ext.rs", Line: 7, Col: 5, Callee: "ext.rs:7:6 closure"}, nil, ""},
		{"operator in a method", Edge{Line: 8, Col: 17, Callee: "fixture.rs:1:1 add"}, []string{"op-binary"}, "op-binary"},
		{"fmt in a method", Edge{Line: 9, Col: 9, Callee: "fixture.rs:1:1 fmt", Via: "std"}, []string{"fmt"}, "fmt"},
		{"drop at the end of a closure", Edge{Line: 17, Col: 5, Callee: "fixture.rs:1:1 drop"}, []string{"drop"}, "drop"},
		{"for in a loop of a function", Edge{Line: 18, Col: 14, Callee: "fixture.rs:1:1 into_iter"}, []string{"for-into-iter"}, "for-into-iter"},
	} {
		res, err := ResolveRustFiles(srcs, "fixture.rs", c.kinds, []Edge{c.e})
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if r := res[0]; r.Implicit != (c.kind != "") || r.Kind != c.kind {
			t.Errorf("%s: %+v", c.name, r)
		}
	}
}

// A thread entry in another file of a combo fixture (`carrier.rs`, the crate `ext`) is claimed by its kind in the file the site names.
func TestResolveRustThreadSitesInOtherFiles(t *testing.T) {
	srcs := map[string][]byte{
		"fixture.rs":     []byte("fn v() {}\n"),
		"carrier.rs":     []byte("pub fn c() {\n    let h = std::thread::spawn(|| 1);\n    std::thread::scope(|s| {\n        s.spawn(|| 2);\n    });\n}\n"),
		"ext/src/lib.rs": []byte("pub fn e() {\n    let h = std::thread::spawn(|| 1);\n}\n"),
	}
	for _, c := range []struct {
		e    Edge
		kind string
	}{
		{Edge{File: "carrier.rs", Line: 2, Col: 13, Callee: "carrier.rs:2:37 closure", Via: "std"}, "thread-spawn"},
		{Edge{File: "carrier.rs", Line: 4, Col: 11, Callee: "carrier.rs:4:21 closure", Via: "std"}, "thread-scope"},
		{Edge{File: "ext/src/lib.rs", Line: 2, Col: 13, Callee: "ext/src/lib.rs:2:37 closure", Via: "std"}, "thread-spawn"},
	} {
		res, err := ResolveRustFiles(srcs, "fixture.rs", []string{c.kind}, []Edge{c.e})
		if err != nil {
			t.Errorf("%s: %v", c.e.File, err)
			continue
		}
		if r := res[0]; !r.Implicit || r.Kind != c.kind {
			t.Errorf("%s: %+v", c.e.File, r)
		}
	}
}
