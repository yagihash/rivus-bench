package wrap

import "testing"

func TestApplyAndBack(t *testing.T) {
	src := "int f() => x + g(1);\nint h() => 2;\n"
	// the wrapper of an expression body: `=> ` + `px(…, () => ` before the expression, `)` after it
	out, m, err := Apply([]byte(src), []Edit{{1, 11, 0, "px(p('f'), () => "}, {1, 19, 0, ")"}})
	if err != nil {
		t.Fatal(err)
	}
	want := "int f() => px(p('f'), () => x + g(1));\nint h() => 2;\n"
	if string(out) != want {
		t.Fatalf("got %q", out)
	}
	gw := 1 + len("int f() => px(p('f'), () => x + ")
	if got, err := m.Back(1, gw); err != nil || got != 1+len("int f() => x + ") {
		t.Errorf("Back(g) = %d, %v", got, err)
	}
	if got, _ := m.Back(1, 5); got != 5 { // before the first edit
		t.Errorf("Back before = %d", got)
	}
	if got, _ := m.Back(2, 11); got != 11 { // an untouched line
		t.Errorf("Back other line = %d", got)
	}
	// the `;` after the second insertion is back at its own column
	if got, _ := m.Back(1, len("int f() => px(p('f'), () => x + g(1))")+1); got != len("int f() => x + g(1)")+1 {
		t.Errorf("Back after = %d", got)
	}
	if _, err := m.Back(1, 16); err == nil {
		t.Error("a position inside the inserted text was mapped")
	}
}

func TestReplace(t *testing.T) {
	out, m, err := Apply([]byte("a /*m*/b/*e*/;"), []Edit{{1, 2, 5, "<<"}, {1, 8, 5, ">>"}})
	if err != nil || string(out) != "a <<b>>;" {
		t.Fatalf("%q %v", out, err)
	}
	if got, _ := m.Back(1, 8); got != 14 { // the ';'
		t.Errorf("Back(;) = %d", got)
	}
	if got, _ := m.Back(1, 5); got != 8 { // the b
		t.Errorf("Back(b) = %d", got)
	}
}

func TestApplyErrors(t *testing.T) {
	for _, es := range [][]Edit{{{3, 0, 0, "x"}}, {{1, 5, 0, "x"}}, {{1, 0, 0, "a\nb"}}, {{1, 0, 2, "x"}, {1, 1, 0, "y"}}} {
		if _, _, err := Apply([]byte("ab\n"), es); err == nil {
			t.Errorf("%v accepted", es)
		}
	}
}
