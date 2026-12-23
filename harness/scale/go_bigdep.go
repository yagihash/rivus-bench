package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("go", "bigdep", goBigdep)
}

// goBigdep renders bigdep: the library is the module biglib (biglib/, one package, a `replace` of the root module), written once for both
// lanes; the application is package main with M units (M = -api), unit i calling API function i with source i and sinking the result.
// The library never mentions source or sink and never imports the application. Library function f is filler (f < N-M) or API function
// f-(N-M); the filler is in blocks of 8 (see Families) and a function calls only functions of lower index.
func goBigdep(o Options) (Program, error) {
	m := o.APIOrDefault()
	sh, _ := ShapeByName("bigdep")
	sh = sh.WithAPI(m)
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	mod, lib := goReplaced(mod, "biglib")
	srcs := []Source{{"bench.go", []byte(goBench)}, mod, lib}
	filler := o.N - m
	libFiles := (o.N + o.PerFile - 1) / o.PerFile
	for f := 0; f < libFiles; f++ {
		var b strings.Builder
		b.WriteString("package biglib\n")
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			if i < filler {
				b.WriteString(goFiller(i))
			} else {
				for _, l := range lanes {
					b.WriteString("\n" + goAPI(l, i-filler))
				}
			}
		}
		srcs = append(srcs, Source{fmt.Sprintf("biglib/l%04d.go", f), []byte(b.String())})
	}
	type at struct{ src, sink string }
	pos := map[string]at{}
	for f := 0; f < goFiles(m, o.PerFile); f++ {
		name := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		w.Line("package main")
		w.Line("")
		w.Line(`import "biglib"`)
		for i := f * o.PerFile; i < m && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("func %su%d() {", l.Prefix, i))
				w.Open()
				var src, sink Pos
				call := "biglib." + goExp(l, apiNames[i%len(APIKinds)], i)
				if cb := APIKinds[i%len(APIKinds)].Name; strings.HasPrefix(cb, "callback") {
					w.Tok(fmt.Sprintf("f := func(v %s) { ", l.Type))
					sink = w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, v) }", i))
					w.End()
					w.Tok(call + "(")
					src = w.Tok(l.Source + "(")
					w.Tok(fmt.Sprintf("%d), f)", i))
				} else {
					sink = w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, %s(", i, call))
					src = w.Tok(l.Source + "(")
					w.Tok(fmt.Sprintf("%d)))", i))
				}
				w.End()
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(name), sink.At(name)}
			}
		}
		srcs = append(srcs, Source{name, w.Bytes()})
	}
	srcs = append(srcs, goRun(lanes, m, nil, func(l Lane) (c []string) {
		for i := 0; i < m; i++ {
			c = append(c, fmt.Sprintf("%su%d()", l.Prefix, i))
		}
		return
	}))
	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su%d", l.Prefix, r.SinkID)
			r.Source = pos[fmt.Sprintf("%s-%d", l.Name, r.SrcID)].src
			r.Sink = pos[fmt.Sprintf("%s-%d", l.Name, r.SinkID)].sink
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	// functions: the filler, then each lane's variant of the M API functions and the M units; the library is shared by the lanes
	c := Counts{Functions: filler + 2*m*nl, Types: sh.Types(o.N), Sources: m * nl, Sinks: m * nl, LibFiles: libFiles + 1}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// goReplaced makes name a module of its own, in the directory of that name, that the root module requires by `replace`: it returns
// the root go.mod and the dependency's.
func goReplaced(root Source, name string) (Source, Source) {
	dep := Source{name + "/go.mod", []byte(strings.Replace(string(root.Text), "scalebench", name, 1))}
	root.Text = append(root.Text, fmt.Sprintf("\nrequire %[1]s v0.0.0\n\nreplace %[1]s => ./%[1]s\n", name)...)
	return root, dep
}

// apiNames are the Go names of the API kinds, in the order of APIKinds.
var apiNames = []string{"Pass", "Store", "Cb", "Drop", "StoreOther", "CbConst"}

// goAPI is the library function of API function i for a lane: pass, store and callback carry x, the three others do not. The
// constant k is the library's own value; the depth of a chain and the length of the store vary with i. The helpers of pass and
// callback are one function literal, id, at every N, so Counts.Functions does not count them.
func goAPI(l Lane, i int) string {
	t, name, d := l.Type, goExp(l, apiNames[i%len(APIKinds)], i), i/len(APIKinds)%3+1
	k := fmt.Sprint(10 + i%90)
	if l.Name == "string" {
		k = fmt.Sprintf("%q", fmt.Sprintf("k%d", i))
	}
	id := fmt.Sprintf("\tid := func(v %s) %s { return v }\n", t, t)
	switch i % len(APIKinds) {
	case 0: // pass: a chain of d helpers
		return fmt.Sprintf("func %s(x %s) %s {\n%s\treturn %sx%s\n}\n", name, t, t, id, strings.Repeat("id(", d), strings.Repeat(")", d))
	case 1: // store: x into a slice d+1 times, the last one back
		return fmt.Sprintf("func %s(x %s) %s {\n\tvar st []%s\n\tfor len(st) < %d {\n\t\tst = append(st, x)\n\t}\n\treturn st[len(st)-1]\n}\n", name, t, t, t, d+1)
	case 2: // callback: the closure of the application gets x
		return fmt.Sprintf("func %s(x %s, f func(%s)) {\n%s\tf(id(x))\n}\n", name, t, t, id)
	case 3: // drop: ignores x
		return fmt.Sprintf("func %s(_ %s) %s {\n\treturn %s\n}\n", name, t, t, k)
	case 4: // store-other: x is stored, a different value comes back
		return fmt.Sprintf("func %s(x %s) %s {\n\tst := []%s{x}\n\tst = append(st, %s)\n\treturn st[len(st)-1]\n}\n", name, t, t, t, k)
	}
	// callback-const: the closure gets the constant
	return fmt.Sprintf("func %s(x %s, f func(%s)) {\n\tst := []%s{x, %s}\n\tf(st[1])\n}\n", name, t, t, t, k)
}

// goFiller is filler function f: the types of its block when it is the first of the block,
// then its body. Block g is of family g mod 4; constants and the call into block g-4 depend on g.
func goFiller(f int) string {
	g, k := f/8, f%8
	fam := goFamilies[g%len(Families)]
	var b strings.Builder
	if k == 0 {
		b.WriteString("\n" + fmt.Sprintf(fam.types, g))
	}
	cross := ""
	if g >= 4 {
		cross = fmt.Sprintf(fam.cross, g-4)
	}
	b.WriteString("\n" + fmt.Sprintf(fam.funcs[k], g, 2+g*7%11, g-4, cross))
	return b.String()
}

// goFamily is the Go text of a family: its types, the cross-block statement of its last function and the eight functions of Families.
// The verbs are %[1]d the block, %[2]d a constant, %[3]d the block four before (for the call that crosses blocks), %[4]s that call.
type goFamily struct {
	types, cross string
	funcs        [8]string
}

var goFamilies = [4]goFamily{
	{"type Expr%[1]d struct {\n\tKind int\n\tVal  int\n\tL    *Expr%[1]d\n\tR    *Expr%[1]d\n}\n\ntype Visitor%[1]d interface {\n\tLit(v int) int\n\tBin(a, b int) int\n}\n",
		"\tn += Size%[1]d(&Expr%[1]d{Val: n})\n", [8]string{
			"func Accept%[1]d(e *Expr%[1]d, v Visitor%[1]d) int {\n\tif e == nil {\n\t\treturn %[2]d\n\t}\n\tif e.Kind == 0 {\n\t\treturn v.Lit(e.Val)\n\t}\n\treturn v.Bin(Accept%[1]d(e.L, v), Accept%[1]d(e.R, v))\n}\n",
			"func Walk%[1]d(e *Expr%[1]d, f func(int) int) int {\n\tif e == nil {\n\t\treturn 0\n\t}\n\treturn f(e.Val) + Walk%[1]d(e.L, f) + Walk%[1]d(e.R, f)\n}\n",
			"func Eval%[1]d(e *Expr%[1]d) int {\n\tswitch {\n\tcase e == nil:\n\t\treturn 0\n\tcase e.Kind == 0:\n\t\treturn e.Val\n\tcase e.Kind == 1:\n\t\treturn Eval%[1]d(e.L) + Eval%[1]d(e.R)\n\t}\n\treturn Eval%[1]d(e.L) * Eval%[1]d(e.R) %% %[2]d\n}\n",
			"func Depth%[1]d(e *Expr%[1]d) int {\n\tif e == nil {\n\t\treturn 0\n\t}\n\tl, r := Depth%[1]d(e.L), Depth%[1]d(e.R)\n\tif l < r {\n\t\tl = r\n\t}\n\treturn l + 1\n}\n",
			"func Count%[1]d(e *Expr%[1]d) int {\n\tn := Walk%[1]d(e, func(int) int { return 1 })\n\tif n > %[2]d {\n\t\tn = %[2]d\n\t}\n\treturn n\n}\n",
			"func Fold%[1]d(e *Expr%[1]d) *Expr%[1]d {\n\tif e == nil {\n\t\treturn nil\n\t}\n\tif e.Kind == 1 && e.L != nil && e.R != nil && e.L.Kind == 0 && e.R.Kind == 0 {\n\t\treturn &Expr%[1]d{Val: e.L.Val + e.R.Val}\n\t}\n\treturn &Expr%[1]d{Kind: e.Kind, Val: e.Val, L: Fold%[1]d(e.L), R: Fold%[1]d(e.R)}\n}\n",
			"func Negate%[1]d(e *Expr%[1]d) int {\n\tif v := Eval%[1]d(Fold%[1]d(e)); v != 0 {\n\t\treturn -v\n\t}\n\treturn %[2]d\n}\n",
			"func Size%[1]d(e *Expr%[1]d) int {\n\tn := 0\n\tfor ; e != nil; e = e.L {\n\t\tn += Count%[1]d(e) + Depth%[1]d(e)\n\t}\n%[4]s\treturn n\n}\n"}},
	{"type Stack%[1]d struct {\n\tItems []int\n}\n\ntype Ring%[1]d struct {\n\tBuf  []int\n\tHead int\n\tN    int\n}\n",
		"\tDrain%[1]d(&Stack%[1]d{Items: s.Items})\n", [8]string{
			"func Push%[1]d(s *Stack%[1]d, v int) {\n\tif len(s.Items) >= 1<<%[2]d {\n\t\ts.Items = s.Items[1:]\n\t}\n\ts.Items = append(s.Items, v)\n}\n",
			"func Pop%[1]d(s *Stack%[1]d) (int, bool) {\n\tif len(s.Items) == 0 {\n\t\treturn 0, false\n\t}\n\tv := s.Items[len(s.Items)-1]\n\ts.Items = s.Items[:len(s.Items)-1]\n\treturn v, true\n}\n",
			"func Peek%[1]d(s *Stack%[1]d) int {\n\tv, ok := Pop%[1]d(s)\n\tif !ok {\n\t\treturn %[2]d\n\t}\n\tPush%[1]d(s, v)\n\treturn v\n}\n",
			"func Len%[1]d(r *Ring%[1]d) int {\n\tif r.N > len(r.Buf) {\n\t\treturn len(r.Buf)\n\t}\n\treturn r.N\n}\n",
			"func Grow%[1]d(r *Ring%[1]d) {\n\tbuf := make([]int, 2*len(r.Buf)+%[2]d)\n\tfor i := 0; i < Len%[1]d(r); i++ {\n\t\tbuf[i] = r.Buf[(r.Head+i)%%len(r.Buf)]\n\t}\n\tr.Buf, r.Head = buf, 0\n}\n",
			"func Drain%[1]d(s *Stack%[1]d) int {\n\tt := 0\n\tfor {\n\t\tv, ok := Pop%[1]d(s)\n\t\tif !ok {\n\t\t\treturn t\n\t\t}\n\t\tt += v\n\t}\n}\n",
			"func Rotate%[1]d(r *Ring%[1]d, k int) {\n\tif n := Len%[1]d(r); n > 0 {\n\t\tr.Head = (r.Head + k%%n + n) %% len(r.Buf)\n\t}\n}\n",
			"func Clear%[1]d(s *Stack%[1]d) {\n\tfor len(s.Items) > %[2]d {\n\t\tPop%[1]d(s)\n\t}\n\ts.Items = s.Items[:0]\n%[4]s}\n"}},
	{"type List%[1]d struct {\n\tKeys []int\n}\n",
		"\tn += Len%[1]d(&List%[1]d{Keys: []int{n}})\n", [8]string{
			"func Insert%[1]d(l *List%[1]d, k int) {\n\ti := 0\n\tfor i < len(l.Keys) && l.Keys[i] < k {\n\t\ti++\n\t}\n\tl.Keys = append(l.Keys, 0)\n\tcopy(l.Keys[i+1:], l.Keys[i:])\n\tl.Keys[i] = k\n}\n",
			"func Find%[1]d(l *List%[1]d, k int) int {\n\tlo, hi := 0, len(l.Keys)\n\tfor lo < hi {\n\t\tm := (lo + hi) / 2\n\t\tif l.Keys[m] < k {\n\t\t\tlo = m + 1\n\t\t} else {\n\t\t\thi = m\n\t\t}\n\t}\n\tif lo < len(l.Keys) && l.Keys[lo] == k {\n\t\treturn lo\n\t}\n\treturn -1\n}\n",
			"func Remove%[1]d(l *List%[1]d, k int) bool {\n\ti := Find%[1]d(l, k)\n\tif i < 0 {\n\t\treturn false\n\t}\n\tl.Keys = append(l.Keys[:i], l.Keys[i+1:]...)\n\treturn true\n}\n",
			"func Min%[1]d(l *List%[1]d) int {\n\tif len(l.Keys) == 0 {\n\t\treturn %[2]d\n\t}\n\treturn l.Keys[0]\n}\n",
			"func Merge%[1]d(a, b *List%[1]d) *List%[1]d {\n\tout := &List%[1]d{}\n\tfor _, k := range a.Keys {\n\t\tInsert%[1]d(out, k)\n\t}\n\tfor _, k := range b.Keys {\n\t\tInsert%[1]d(out, k)\n\t}\n\treturn out\n}\n",
			"func Split%[1]d(l *List%[1]d, k int) (*List%[1]d, *List%[1]d) {\n\tlo, hi := &List%[1]d{}, &List%[1]d{}\n\tfor _, x := range l.Keys {\n\t\tif x < k {\n\t\t\tInsert%[1]d(lo, x)\n\t\t} else {\n\t\t\tInsert%[1]d(hi, x)\n\t\t}\n\t}\n\treturn lo, hi\n}\n",
			"func Reverse%[1]d(l *List%[1]d) []int {\n\tout := make([]int, 0, len(l.Keys))\n\tfor i := len(l.Keys) - 1; i >= 0; i-- {\n\t\tout = append(out, l.Keys[i])\n\t}\n\treturn out\n}\n",
			"func Len%[1]d(l *List%[1]d) int {\n\tn := 0\n\tfor _, k := range l.Keys {\n\t\tif k >= Min%[1]d(l) {\n\t\t\tn++\n\t\t}\n\t}\n%[4]s\treturn n\n}\n"}},
	{"type Table%[1]d struct {\n\tSlots []int\n\tUsed  int\n}\n",
		"\tPut%[1]d(&Table%[1]d{Slots: make([]int, 4)}, 1)\n", [8]string{
			"func Put%[1]d(t *Table%[1]d, k int) bool {\n\tfor i := 0; i < len(t.Slots); i++ {\n\t\tj := (k*%[2]d + i) %% len(t.Slots)\n\t\tif t.Slots[j] == 0 || t.Slots[j] == k {\n\t\t\tt.Slots[j] = k\n\t\t\tt.Used++\n\t\t\treturn true\n\t\t}\n\t}\n\treturn false\n}\n",
			"func Get%[1]d(t *Table%[1]d, k int) int {\n\tfor i := 0; i < len(t.Slots); i++ {\n\t\tj := (k*%[2]d + i) %% len(t.Slots)\n\t\tif t.Slots[j] == k {\n\t\t\treturn j\n\t\t}\n\t\tif t.Slots[j] == 0 {\n\t\t\tbreak\n\t\t}\n\t}\n\treturn -1\n}\n",
			"func Probe%[1]d(t *Table%[1]d, k int) int {\n\tn := 0\n\tfor Get%[1]d(t, k+n) >= 0 && n < %[2]d {\n\t\tn++\n\t}\n\treturn n\n}\n",
			"func Resize%[1]d(t *Table%[1]d) {\n\tbig := &Table%[1]d{Slots: make([]int, 2*len(t.Slots)+%[2]d)}\n\tfor _, k := range t.Slots {\n\t\tif k != 0 {\n\t\t\tPut%[1]d(big, k)\n\t\t}\n\t}\n\t*t = *big\n}\n",
			"func Checksum%[1]d(t *Table%[1]d) int {\n\ts := %[2]d\n\tfor _, k := range t.Slots {\n\t\ts = s*31 + k + Probe%[1]d(t, k)\n\t}\n\tif s < 0 {\n\t\ts = -s\n\t}\n\treturn s\n}\n",
			"func Remove%[1]d(t *Table%[1]d, k int) bool {\n\tj := Get%[1]d(t, k)\n\tif j < 0 {\n\t\treturn false\n\t}\n\tt.Slots[j] = 0\n\tt.Used--\n\treturn true\n}\n",
			"func Has%[1]d(t *Table%[1]d, k int) bool {\n\treturn Get%[1]d(t, k) >= 0 || Probe%[1]d(t, k) > %[2]d\n}\n",
			"func Clear%[1]d(t *Table%[1]d) {\n\tfor i := range t.Slots {\n\t\tt.Slots[i] = 0\n\t}\n\tt.Used = 0\n\tif Checksum%[1]d(t) != %[2]d {\n\t\tResize%[1]d(t)\n\t}\n%[4]s}\n"}},
}
