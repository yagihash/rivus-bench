package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("dart", "bigdep", dartBigdep)
}

// dartBigdep renders bigdep: the library is the path package biglib (biglib/, one library that exports its files, which import it back),
// written once for both lanes; the application imports package:biglib/biglib.dart and has M units (M = -api), unit i calling API
// function i with source i and sinking the result. The library never mentions source or sink and never imports the application.
// Library function f is filler (f < N-M) or API function f-(N-M); the filler is in blocks of 8 (see Families).
func dartBigdep(o Options) (Program, error) {
	m := o.APIOrDefault()
	sh, _ := ShapeByName("bigdep")
	sh = sh.WithAPI(m)
	lanes := dartLanes(o)
	ver, _, err := readToolchain(o.Root, "dart")
	if err != nil {
		return Program{}, err
	}
	pub := func(path, name, deps string) Source {
		return Source{path, []byte("name: " + name + "\npublish_to: none\n\nenvironment:\n  sdk: ^" + ver + "\n" + deps)}
	}
	srcs := []Source{{"bench.dart", []byte(dartBench)}, pub("pubspec.yaml", "scalebench", "\ndependencies:\n  biglib:\n    path: biglib\n"), pub("biglib/pubspec.yaml", "biglib", "")}
	filler := o.N - m
	libFiles := (o.N + o.PerFile - 1) / o.PerFile
	var exports strings.Builder
	for f := 0; f < libFiles; f++ {
		pieces := []string{"import '../biglib.dart';\n"}
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			if i < filler {
				pieces = append(pieces, dartFiller(i))
			} else {
				for _, l := range lanes {
					pieces = append(pieces, dartAPI(l, i-filler))
				}
			}
		}
		name := fmt.Sprintf("l%04d.dart", f)
		fmt.Fprintf(&exports, "export 'src/%s';\n", name)
		srcs = append(srcs, Source{"biglib/lib/src/" + name, []byte(strings.Join(pieces, "\n"))})
	}
	srcs = append(srcs, Source{"biglib/lib/biglib.dart", []byte(exports.String())})
	type at struct{ src, sink string }
	pos := map[string]at{}
	files := dartLayout(m, o.PerFile, 1)
	for _, df := range files {
		w := &Writer{Indent: "  "}
		w.Line("import 'package:biglib/biglib.dart';")
		w.Line("import 'bench.dart';")
		for i := df.Lo; i < df.Hi; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("void %su%d() {", l.Prefix, i))
				w.Open()
				var src, sink Pos
				kind := APIKinds[i%len(APIKinds)].Name
				call := dartExp(l, i)
				if strings.HasPrefix(kind, "callback") {
					w.Tok(fmt.Sprintf("void f(%s v) { ", l.Type))
					sink = w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, v); }", i))
					w.End()
					w.Tok(call + "(")
					src = w.Tok(l.Source + "(")
					w.Tok(fmt.Sprintf("%d), f);", i))
				} else {
					sink = w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, %s(", i, call))
					src = w.Tok(l.Source + "(")
					w.Tok(fmt.Sprintf("%d)));", i))
				}
				w.End()
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(df.Path), sink.At(df.Path)}
			}
		}
		srcs = append(srcs, Source{df.Path, w.Bytes()})
	}
	srcs = append(srcs, dartRun(len(files), lanes, m))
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
	c := Counts{Functions: filler + 2*m*nl, Types: sh.Types(o.N), Sources: m * nl, Sinks: m * nl, LibFiles: libFiles + 2}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// dartAPINames are the Dart names of the API kinds, in the order of APIKinds.
var dartAPINames = []string{"pass", "store", "cb", "drop", "storeOther", "cbConst"}

// dartExp is the name of API function i for a lane: pass0, s_pass0.
func dartExp(l Lane, i int) string {
	return fmt.Sprintf("%s%s%d", l.Prefix, dartAPINames[i%len(APIKinds)], i)
}

// dartAPI is the library function of API function i for a lane: pass, store and callback carry x, the three others do not. The
// constant k is the library's own value; the depth of a chain and the length of the store vary with i.
func dartAPI(l Lane, i int) string {
	t, name, d := l.Type, dartExp(l, i), i/len(APIKinds)%3+1
	k := fmt.Sprint(10 + i%90)
	if l.Name == "string" {
		k = fmt.Sprintf("'k%d'", i)
	}
	id := fmt.Sprintf("  %[1]s id(%[1]s v) => v;\n", t)
	switch i % len(APIKinds) {
	case 0: // pass: a chain of d helpers
		return fmt.Sprintf("%s %s(%s x) {\n%s  return %sx%s;\n}\n", t, name, t, id, strings.Repeat("id(", d), strings.Repeat(")", d))
	case 1: // store: x into a list d+1 times, the last one back
		return fmt.Sprintf("%[1]s %[2]s(%[1]s x) {\n  final st = <%[1]s>[];\n  while (st.length < %[3]d) {\n    st.add(x);\n  }\n  return st.last;\n}\n", t, name, d+1)
	case 2: // callback: the closure of the application gets x
		return fmt.Sprintf("void %s(%s x, void Function(%s) f) {\n%s  f(id(x));\n}\n", name, t, t, id)
	case 3: // drop: ignores x
		return fmt.Sprintf("%s %s(%s _) {\n  return %s;\n}\n", t, name, t, k)
	case 4: // store-other: x is stored, a different value comes back
		return fmt.Sprintf("%[1]s %[2]s(%[1]s x) {\n  final st = <%[1]s>[x];\n  st.add(%[3]s);\n  return st.last;\n}\n", t, name, k)
	}
	// callback-const: the closure gets the constant
	return fmt.Sprintf("void %[1]s(%[2]s x, void Function(%[2]s) f) {\n  final st = <%[2]s>[x, %[3]s];\n  f(st[1]);\n}\n", name, t, k)
}

// dartFiller is filler function f: the types of its block when it is the first of the block, then its body. Block g is of family
// g mod 4; constants and the call into block g-4 depend on g.
func dartFiller(f int) string {
	g, k := f/8, f%8
	fam := dartFamilies[g%len(Families)]
	var b strings.Builder
	if k == 0 {
		b.WriteString(fmt.Sprintf(fam.types, g) + "\n")
	}
	cross := ""
	if g >= 4 {
		cross = fmt.Sprintf(fam.cross, g-4)
	}
	b.WriteString(fmt.Sprintf(fam.funcs[k], g, 2+g*7%11, g-4, cross))
	return b.String()
}

// dartFamily is the Dart text of a family, with the verbs of goFamily.
type dartFamily struct {
	types, cross string
	funcs        [8]string
}

var dartFamilies = [4]dartFamily{
	{"class Expr%[1]d {\n  int kind;\n  int val;\n  Expr%[1]d? l;\n  Expr%[1]d? r;\n  Expr%[1]d({this.kind = 0, this.val = 0, this.l, this.r});\n}\n\nabstract class Visitor%[1]d {\n  int lit(int v);\n  int bin(int a, int b);\n}\n",
		"  n += size%[1]d(Expr%[1]d(val: n));\n", [8]string{
			"int accept%[1]d(Expr%[1]d? e, Visitor%[1]d v) {\n  if (e == null) {\n    return %[2]d;\n  }\n  if (e.kind == 0) {\n    return v.lit(e.val);\n  }\n  return v.bin(accept%[1]d(e.l, v), accept%[1]d(e.r, v));\n}\n",
			"int walk%[1]d(Expr%[1]d? e, int Function(int) f) {\n  if (e == null) {\n    return 0;\n  }\n  return f(e.val) + walk%[1]d(e.l, f) + walk%[1]d(e.r, f);\n}\n",
			"int eval%[1]d(Expr%[1]d? e) {\n  if (e == null) {\n    return 0;\n  }\n  switch (e.kind) {\n    case 0:\n      return e.val;\n    case 1:\n      return eval%[1]d(e.l) + eval%[1]d(e.r);\n  }\n  return eval%[1]d(e.l) * eval%[1]d(e.r) %% %[2]d;\n}\n",
			"int depth%[1]d(Expr%[1]d? e) {\n  if (e == null) {\n    return 0;\n  }\n  var l = depth%[1]d(e.l);\n  final r = depth%[1]d(e.r);\n  if (l < r) {\n    l = r;\n  }\n  return l + 1;\n}\n",
			"int count%[1]d(Expr%[1]d? e) {\n  var n = walk%[1]d(e, (_) => 1);\n  if (n > %[2]d) {\n    n = %[2]d;\n  }\n  return n;\n}\n",
			"Expr%[1]d? fold%[1]d(Expr%[1]d? e) {\n  if (e == null) {\n    return null;\n  }\n  final l = e.l, r = e.r;\n  if (e.kind == 1 && l != null && r != null && l.kind == 0 && r.kind == 0) {\n    return Expr%[1]d(val: l.val + r.val);\n  }\n  return Expr%[1]d(kind: e.kind, val: e.val, l: fold%[1]d(l), r: fold%[1]d(r));\n}\n",
			"int negate%[1]d(Expr%[1]d? e) {\n  final v = eval%[1]d(fold%[1]d(e));\n  if (v != 0) {\n    return -v;\n  }\n  return %[2]d;\n}\n",
			"int size%[1]d(Expr%[1]d? e) {\n  var n = 0;\n  for (; e != null; e = e.l) {\n    n += count%[1]d(e) + depth%[1]d(e);\n  }\n%[4]s  return n;\n}\n"}},
	{"class Stack%[1]d {\n  List<int> items;\n  Stack%[1]d(this.items);\n}\n\nclass Ring%[1]d {\n  List<int> buf;\n  int head;\n  int n;\n  Ring%[1]d(this.buf, this.head, this.n);\n}\n",
		"  drain%[1]d(Stack%[1]d(<int>[1]));\n", [8]string{
			"void push%[1]d(Stack%[1]d s, int v) {\n  if (s.items.length >= 1 << %[2]d) {\n    s.items = s.items.sublist(1);\n  }\n  s.items.add(v);\n}\n",
			"int? pop%[1]d(Stack%[1]d s) {\n  if (s.items.isEmpty) {\n    return null;\n  }\n  return s.items.removeLast();\n}\n",
			"int peek%[1]d(Stack%[1]d s) {\n  final v = pop%[1]d(s);\n  if (v == null) {\n    return %[2]d;\n  }\n  push%[1]d(s, v);\n  return v;\n}\n",
			"int len%[1]d(Ring%[1]d r) {\n  if (r.n > r.buf.length) {\n    return r.buf.length;\n  }\n  return r.n;\n}\n",
			"void grow%[1]d(Ring%[1]d r) {\n  final buf = List<int>.filled(2 * r.buf.length + %[2]d, 0);\n  for (var i = 0; i < len%[1]d(r); i++) {\n    buf[i] = r.buf[(r.head + i) %% r.buf.length];\n  }\n  r.buf = buf;\n  r.head = 0;\n}\n",
			"int drain%[1]d(Stack%[1]d s) {\n  var t = 0;\n  while (true) {\n    final v = pop%[1]d(s);\n    if (v == null) {\n      return t;\n    }\n    t += v;\n  }\n}\n",
			"void rotate%[1]d(Ring%[1]d r, int k) {\n  final n = len%[1]d(r);\n  if (n > 0) {\n    r.head = (r.head + k %% n + n) %% r.buf.length;\n  }\n}\n",
			"void clear%[1]d(Stack%[1]d s) {\n  while (s.items.length > %[2]d) {\n    pop%[1]d(s);\n  }\n  s.items = <int>[];\n%[4]s}\n"}},
	{"class List%[1]d {\n  List<int> keys;\n  List%[1]d(this.keys);\n}\n",
		"  n += len%[1]d(List%[1]d(<int>[n]));\n", [8]string{
			"void insert%[1]d(List%[1]d l, int k) {\n  var i = 0;\n  while (i < l.keys.length && l.keys[i] < k) {\n    i++;\n  }\n  l.keys.insert(i, k);\n}\n",
			"int find%[1]d(List%[1]d l, int k) {\n  var lo = 0, hi = l.keys.length;\n  while (lo < hi) {\n    final m = (lo + hi) ~/ 2;\n    if (l.keys[m] < k) {\n      lo = m + 1;\n    } else {\n      hi = m;\n    }\n  }\n  if (lo < l.keys.length && l.keys[lo] == k) {\n    return lo;\n  }\n  return -1;\n}\n",
			"bool remove%[1]d(List%[1]d l, int k) {\n  final i = find%[1]d(l, k);\n  if (i < 0) {\n    return false;\n  }\n  l.keys.removeAt(i);\n  return true;\n}\n",
			"int min%[1]d(List%[1]d l) {\n  if (l.keys.isEmpty) {\n    return %[2]d;\n  }\n  return l.keys[0];\n}\n",
			"List%[1]d merge%[1]d(List%[1]d a, List%[1]d b) {\n  final out = List%[1]d(<int>[]);\n  for (final k in a.keys) {\n    insert%[1]d(out, k);\n  }\n  for (final k in b.keys) {\n    insert%[1]d(out, k);\n  }\n  return out;\n}\n",
			"(List%[1]d, List%[1]d) split%[1]d(List%[1]d l, int k) {\n  final lo = List%[1]d(<int>[]), hi = List%[1]d(<int>[]);\n  for (final x in l.keys) {\n    if (x < k) {\n      insert%[1]d(lo, x);\n    } else {\n      insert%[1]d(hi, x);\n    }\n  }\n  return (lo, hi);\n}\n",
			"List<int> reverse%[1]d(List%[1]d l) {\n  final out = <int>[];\n  for (var i = l.keys.length - 1; i >= 0; i--) {\n    out.add(l.keys[i]);\n  }\n  return out;\n}\n",
			"int len%[1]d(List%[1]d l) {\n  var n = 0;\n  for (final k in l.keys) {\n    if (k >= min%[1]d(l)) {\n      n++;\n    }\n  }\n%[4]s  return n;\n}\n"}},
	{"class Table%[1]d {\n  List<int> slots;\n  int used;\n  Table%[1]d(this.slots, this.used);\n}\n",
		"  put%[1]d(Table%[1]d(List<int>.filled(4, 0), 0), 1);\n", [8]string{
			"bool put%[1]d(Table%[1]d t, int k) {\n  for (var i = 0; i < t.slots.length; i++) {\n    final j = (k * %[2]d + i) %% t.slots.length;\n    if (t.slots[j] == 0 || t.slots[j] == k) {\n      t.slots[j] = k;\n      t.used++;\n      return true;\n    }\n  }\n  return false;\n}\n",
			"int get%[1]d(Table%[1]d t, int k) {\n  for (var i = 0; i < t.slots.length; i++) {\n    final j = (k * %[2]d + i) %% t.slots.length;\n    if (t.slots[j] == k) {\n      return j;\n    }\n    if (t.slots[j] == 0) {\n      break;\n    }\n  }\n  return -1;\n}\n",
			"int probe%[1]d(Table%[1]d t, int k) {\n  var n = 0;\n  while (get%[1]d(t, k + n) >= 0 && n < %[2]d) {\n    n++;\n  }\n  return n;\n}\n",
			"void resize%[1]d(Table%[1]d t) {\n  final big = Table%[1]d(List<int>.filled(2 * t.slots.length + %[2]d, 0), 0);\n  for (final k in t.slots) {\n    if (k != 0) {\n      put%[1]d(big, k);\n    }\n  }\n  t.slots = big.slots;\n  t.used = big.used;\n}\n",
			"int checksum%[1]d(Table%[1]d t) {\n  var s = %[2]d;\n  for (final k in t.slots) {\n    s = (s * 31 + k + probe%[1]d(t, k)) & 0xffffff;\n  }\n  return s;\n}\n",
			"bool remove%[1]d(Table%[1]d t, int k) {\n  final j = get%[1]d(t, k);\n  if (j < 0) {\n    return false;\n  }\n  t.slots[j] = 0;\n  t.used--;\n  return true;\n}\n",
			"bool has%[1]d(Table%[1]d t, int k) {\n  return get%[1]d(t, k) >= 0 || probe%[1]d(t, k) > %[2]d;\n}\n",
			"void clear%[1]d(Table%[1]d t) {\n  for (var i = 0; i < t.slots.length; i++) {\n    t.slots[i] = 0;\n  }\n  t.used = 0;\n  if (checksum%[1]d(t) != %[2]d) {\n    resize%[1]d(t);\n  }\n%[4]s}\n"}},
}
