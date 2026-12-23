package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterShape("rust", "bigdep", rustBigdep)
}

// rustBigdep renders bigdep: the library is the path crate biglib (biglib/, lib.rs declares the files, which see each other by
// `use crate::*`), written once for both lanes; the application is the root crate with M units (M = -api), unit i calling API function
// i with source i and sinking the result. The library never mentions source or sink and never uses the application. Library function f
// is filler (f < N-M) or API function f-(N-M); the filler is in blocks of 8 (see Families).
func rustBigdep(o Options) (Program, error) {
	m := o.APIOrDefault()
	sh, _ := ShapeByName("bigdep")
	sh = sh.WithAPI(m)
	lanes := rustLanes(o)
	filler := o.N - m
	libFiles := (o.N + o.PerFile - 1) / o.PerFile
	srcs := []Source{{"biglib/Cargo.toml", []byte(rustLibCargo("biglib"))}}
	var lib strings.Builder
	lib.WriteString("#![allow(unused)]\n\n")
	for f := 0; f < libFiles; f++ {
		pieces := []string{"use crate::*;\n"}
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			if i < filler {
				pieces = append(pieces, rustFiller(i))
			} else {
				for _, l := range lanes {
					pieces = append(pieces, rustAPI(l, i-filler))
				}
			}
		}
		fmt.Fprintf(&lib, "pub mod l%04[1]d;\npub use l%04[1]d::*;\n", f)
		srcs = append(srcs, Source{fmt.Sprintf("biglib/src/l%04d.rs", f), []byte(strings.Join(pieces, "\n"))})
	}
	srcs = append(srcs, Source{"biglib/src/lib.rs", []byte(lib.String())})
	type at struct{ src, sink string }
	pos := map[string]at{}
	calls := map[string][]string{}
	sources := map[string]int{}
	ps := rustParts(m, o.PerFile, 1)
	for _, part := range ps {
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		for i := part.Lo; i < part.Hi; i++ {
			for _, l := range lanes {
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %su%d() {", l.Prefix, i))
				w.Open()
				var src, sink Pos
				call := "biglib::" + rustExp(l, i)
				if strings.HasPrefix(APIKinds[i%len(APIKinds)].Name, "callback") {
					w.Tok(fmt.Sprintf("let f = |v: %s| { ", l.Type))
					sink = w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, %sv); };", i, ampOf(l)))
					w.End()
					w.Tok(call + "(")
					src = w.Tok(l.Source + "(")
					w.Tok(fmt.Sprintf("%d), &f);", i))
				} else {
					sink = w.Tok(l.Sink + "(")
					w.Tok(fmt.Sprintf("%d, %s%s(", i, ampOf(l), call))
					src = w.Tok(l.Source + "(")
					w.Tok(fmt.Sprintf("%d)));", i))
				}
				w.End()
				w.Close()
				w.Line("}")
				pos[fmt.Sprintf("%s-%d", l.Name, i)] = at{src.At(part.Name), sink.At(part.Name)}
				calls[l.Name] = append(calls[l.Name], fmt.Sprintf("%s::%su%d()", part.Mod, l.Prefix, i))
			}
		}
		srcs = append(srcs, Source{part.Name, w.Bytes()})
	}
	var flows []Flow
	for _, l := range lanes {
		sources[l.Name] = m
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su%d", l.Prefix, r.SinkID)
			r.Source = pos[fmt.Sprintf("%s-%d", l.Name, r.SrcID)].src
			r.Sink = pos[fmt.Sprintf("%s-%d", l.Name, r.SinkID)].sink
			flows = append(flows, r)
		}
	}
	srcs = append(srcs, rustPathDep(rustSupportParts(ps), "biglib")...)
	srcs = append(srcs, rustRun(calls, sources))
	nl := len(lanes)
	// functions: the filler, then each lane's variant of the M API functions and the M units; the library is shared by the lanes
	c := Counts{Functions: filler + 2*m*nl, Types: sh.Types(o.N), Sources: m * nl, Sinks: m * nl, LibFiles: libFiles + 2}
	return Program{Sources: srcs, Flows: flows, Meta: Meta{Counts: c}}, nil
}

// rustLibCargo is the Cargo.toml of a path crate.
func rustLibCargo(name string) string {
	return `[package]
name = "` + name + `"
version = "0.0.0"
edition = "2024"
publish = false

[lib]
path = "src/lib.rs"
`
}

// rustPathDep adds the path crate name, in the directory of that name, to the Cargo.toml of the support files.
func rustPathDep(sup []Source, name string) []Source {
	for i := range sup {
		if sup[i].Name == "Cargo.toml" {
			sup[i].Text = append(sup[i].Text, fmt.Sprintf("\n[dependencies]\n%[1]s = { path = \"%[1]s\" }\n", name)...)
		}
	}
	return sup
}

// rustAPINames are the Rust names of the API kinds, in the order of APIKinds.
var rustAPINames = []string{"pass", "store", "cb", "drop", "store_other", "cb_const"}

// rustExp is the name of API function i for a lane: pass0, s_pass0.
func rustExp(l Lane, i int) string {
	return fmt.Sprintf("%s%s%d", l.Prefix, rustAPINames[i%len(APIKinds)], i)
}

// rustAPI is the library function of API function i for a lane: pass, store and callback carry x, the three others do not. The
// constant k is the library's own value; the depth of a chain and the length of the store vary with i. The helper of pass and
// callback is a nested fn id: a real function that Counts.Functions does not count.
func rustAPI(l Lane, i int) string {
	t, name, d := l.Type, rustExp(l, i), i/len(APIKinds)%3+1
	k := fmt.Sprint(10 + i%90)
	if l.Name == "string" {
		k = fmt.Sprintf("String::from(\"k%d\")", i)
	}
	id := fmt.Sprintf("    fn id(v: %[1]s) -> %[1]s {\n        v\n    }\n", t)
	switch i % len(APIKinds) {
	case 0: // pass: a chain of d helpers
		return fmt.Sprintf("pub fn %[1]s(x: %[3]s) -> %[3]s {\n%[2]s    %[4]sx%[5]s\n}\n", name, id, t, strings.Repeat("id(", d), strings.Repeat(")", d))
	case 1: // store: x into a vector d+1 times, the last one back
		return fmt.Sprintf("pub fn %[1]s(x: %[2]s) -> %[2]s {\n    let mut st: Vec<%[2]s> = Vec::new();\n    while st.len() < %[3]d {\n        st.push(x.clone());\n    }\n    st.pop().unwrap()\n}\n", name, t, d+1)
	case 2: // callback: the closure of the application gets x
		return fmt.Sprintf("pub fn %[1]s(x: %[2]s, f: &dyn Fn(%[2]s)) {\n%[3]s    f(id(x));\n}\n", name, t, id)
	case 3: // drop: ignores x
		return fmt.Sprintf("pub fn %[1]s(_x: %[2]s) -> %[2]s {\n    %[3]s\n}\n", name, t, k)
	case 4: // store-other: x is stored, a different value comes back
		return fmt.Sprintf("pub fn %[1]s(x: %[2]s) -> %[2]s {\n    let mut st: Vec<%[2]s> = vec![x];\n    st.push(%[3]s);\n    st.pop().unwrap()\n}\n", name, t, k)
	}
	// callback-const: the closure gets the constant
	return fmt.Sprintf("pub fn %[1]s(x: %[2]s, f: &dyn Fn(%[2]s)) {\n    let st: Vec<%[2]s> = vec![x, %[3]s];\n    f(st[1].clone());\n}\n", name, t, k)
}

// rustFiller is filler function f: the types of its block when it is the first of the block, then its body. Block g is of family
// g mod 4; constants and the call into block g-4 depend on g.
func rustFiller(f int) string {
	g, k := f/8, f%8
	fam := rustFamilies[g%len(Families)]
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

// rustFamily is the Rust text of a family, with the verbs of goFamily.
type rustFamily struct {
	types, cross string
	funcs        [8]string
}

var rustFamilies = [4]rustFamily{
	{`pub struct Expr%[1]d {
    pub kind: i64,
    pub val: i64,
    pub l: Option<Box<Expr%[1]d>>,
    pub r: Option<Box<Expr%[1]d>>,
}

pub trait Visitor%[1]d {
    fn lit(&self, v: i64) -> i64;
    fn bin(&self, a: i64, b: i64) -> i64;
}
`, "    n += size%[1]d(Some(&Expr%[1]d { kind: 0, val: n, l: None, r: None }));\n", [8]string{
		`pub fn accept%[1]d(e: Option<&Expr%[1]d>, v: &dyn Visitor%[1]d) -> i64 {
    let Some(e) = e else {
        return %[2]d;
    };
    if e.kind == 0 {
        return v.lit(e.val);
    }
    v.bin(accept%[1]d(e.l.as_deref(), v), accept%[1]d(e.r.as_deref(), v))
}
`, `pub fn walk%[1]d(e: Option<&Expr%[1]d>, f: &dyn Fn(i64) -> i64) -> i64 {
    let Some(e) = e else {
        return 0;
    };
    f(e.val) + walk%[1]d(e.l.as_deref(), f) + walk%[1]d(e.r.as_deref(), f)
}
`, `pub fn eval%[1]d(e: Option<&Expr%[1]d>) -> i64 {
    let Some(e) = e else {
        return 0;
    };
    match e.kind {
        0 => e.val,
        1 => eval%[1]d(e.l.as_deref()) + eval%[1]d(e.r.as_deref()),
        _ => eval%[1]d(e.l.as_deref()) * eval%[1]d(e.r.as_deref()) %% %[2]d,
    }
}
`, `pub fn depth%[1]d(e: Option<&Expr%[1]d>) -> i64 {
    let Some(e) = e else {
        return 0;
    };
    let mut l = depth%[1]d(e.l.as_deref());
    let r = depth%[1]d(e.r.as_deref());
    if l < r {
        l = r;
    }
    l + 1
}
`, `pub fn count%[1]d(e: Option<&Expr%[1]d>) -> i64 {
    let mut n = walk%[1]d(e, &|_| 1);
    if n > %[2]d {
        n = %[2]d;
    }
    n
}
`, `pub fn fold%[1]d(e: Option<&Expr%[1]d>) -> Option<Box<Expr%[1]d>> {
    let e = e?;
    if let (1, Some(l), Some(r)) = (e.kind, e.l.as_deref(), e.r.as_deref()) {
        if l.kind == 0 && r.kind == 0 {
            return Some(Box::new(Expr%[1]d { kind: 0, val: l.val + r.val, l: None, r: None }));
        }
    }
    Some(Box::new(Expr%[1]d { kind: e.kind, val: e.val, l: fold%[1]d(e.l.as_deref()), r: fold%[1]d(e.r.as_deref()) }))
}
`, `pub fn negate%[1]d(e: Option<&Expr%[1]d>) -> i64 {
    let v = eval%[1]d(fold%[1]d(e).as_deref());
    if v != 0 {
        return -v;
    }
    %[2]d
}
`, `pub fn size%[1]d(e: Option<&Expr%[1]d>) -> i64 {
    let mut n = 0;
    let mut e = e;
    while let Some(x) = e {
        n += count%[1]d(Some(x)) + depth%[1]d(Some(x));
        e = x.l.as_deref();
    }
%[4]s    n
}
`}},
	{`pub struct Stack%[1]d {
    pub items: Vec<i64>,
}

pub struct Ring%[1]d {
    pub buf: Vec<i64>,
    pub head: usize,
    pub n: usize,
}
`, "    drain%[1]d(&mut Stack%[1]d { items: vec![1] });\n", [8]string{
		`pub fn push%[1]d(s: &mut Stack%[1]d, v: i64) {
    if s.items.len() >= 1 << %[2]d {
        s.items.remove(0);
    }
    s.items.push(v);
}
`, `pub fn pop%[1]d(s: &mut Stack%[1]d) -> Option<i64> {
    if s.items.is_empty() {
        return None;
    }
    s.items.pop()
}
`, `pub fn peek%[1]d(s: &mut Stack%[1]d) -> i64 {
    let Some(v) = pop%[1]d(s) else {
        return %[2]d;
    };
    push%[1]d(s, v);
    v
}
`, `pub fn len%[1]d(r: &Ring%[1]d) -> usize {
    if r.n > r.buf.len() {
        return r.buf.len();
    }
    r.n
}
`, `pub fn grow%[1]d(r: &mut Ring%[1]d) {
    let mut buf = vec![0; 2 * r.buf.len() + %[2]d];
    for i in 0..len%[1]d(r) {
        buf[i] = r.buf[(r.head + i) %% r.buf.len()];
    }
    r.buf = buf;
    r.head = 0;
}
`, `pub fn drain%[1]d(s: &mut Stack%[1]d) -> i64 {
    let mut t = 0;
    loop {
        let Some(v) = pop%[1]d(s) else {
            return t;
        };
        t += v;
    }
}
`, `pub fn rotate%[1]d(r: &mut Ring%[1]d, k: usize) {
    let n = len%[1]d(r);
    if n > 0 {
        r.head = (r.head + k %% n + n) %% r.buf.len();
    }
}
`, `pub fn clear%[1]d(s: &mut Stack%[1]d) {
    while s.items.len() > %[2]d {
        pop%[1]d(s);
    }
    s.items = Vec::new();
%[4]s}
`}},
	{`pub struct List%[1]d {
    pub keys: Vec<i64>,
}
`, "    n += len%[1]d(&List%[1]d { keys: vec![n] });\n", [8]string{
		`pub fn insert%[1]d(l: &mut List%[1]d, k: i64) {
    let mut i = 0;
    while i < l.keys.len() && l.keys[i] < k {
        i += 1;
    }
    l.keys.insert(i, k);
}
`, `pub fn find%[1]d(l: &List%[1]d, k: i64) -> i64 {
    let (mut lo, mut hi) = (0, l.keys.len());
    while lo < hi {
        let m = (lo + hi) / 2;
        if l.keys[m] < k {
            lo = m + 1;
        } else {
            hi = m;
        }
    }
    if lo < l.keys.len() && l.keys[lo] == k {
        return lo as i64;
    }
    -1
}
`, `pub fn remove%[1]d(l: &mut List%[1]d, k: i64) -> bool {
    let i = find%[1]d(l, k);
    if i < 0 {
        return false;
    }
    l.keys.remove(i as usize);
    true
}
`, `pub fn min%[1]d(l: &List%[1]d) -> i64 {
    if l.keys.is_empty() {
        return %[2]d;
    }
    l.keys[0]
}
`, `pub fn merge%[1]d(a: &List%[1]d, b: &List%[1]d) -> List%[1]d {
    let mut out = List%[1]d { keys: Vec::new() };
    for &k in &a.keys {
        insert%[1]d(&mut out, k);
    }
    for &k in &b.keys {
        insert%[1]d(&mut out, k);
    }
    out
}
`, `pub fn split%[1]d(l: &List%[1]d, k: i64) -> (List%[1]d, List%[1]d) {
    let mut lo = List%[1]d { keys: Vec::new() };
    let mut hi = List%[1]d { keys: Vec::new() };
    for &x in &l.keys {
        if x < k {
            insert%[1]d(&mut lo, x);
        } else {
            insert%[1]d(&mut hi, x);
        }
    }
    (lo, hi)
}
`, `pub fn reverse%[1]d(l: &List%[1]d) -> Vec<i64> {
    let mut out = Vec::new();
    for i in (0..l.keys.len()).rev() {
        out.push(l.keys[i]);
    }
    out
}
`, `pub fn len%[1]d(l: &List%[1]d) -> i64 {
    let mut n = 0;
    for &k in &l.keys {
        if k >= min%[1]d(l) {
            n += 1;
        }
    }
%[4]s    n
}
`}},
	{`pub struct Table%[1]d {
    pub slots: Vec<i64>,
    pub used: i64,
}
`, "    put%[1]d(&mut Table%[1]d { slots: vec![0; 4], used: 0 }, 1);\n", [8]string{
		`pub fn put%[1]d(t: &mut Table%[1]d, k: i64) -> bool {
    for i in 0..t.slots.len() {
        let j = (k * %[2]d + i as i64).rem_euclid(t.slots.len() as i64) as usize;
        if t.slots[j] == 0 || t.slots[j] == k {
            t.slots[j] = k;
            t.used += 1;
            return true;
        }
    }
    false
}
`, `pub fn get%[1]d(t: &Table%[1]d, k: i64) -> i64 {
    for i in 0..t.slots.len() {
        let j = (k * %[2]d + i as i64).rem_euclid(t.slots.len() as i64) as usize;
        if t.slots[j] == k {
            return j as i64;
        }
        if t.slots[j] == 0 {
            break;
        }
    }
    -1
}
`, `pub fn probe%[1]d(t: &Table%[1]d, k: i64) -> i64 {
    let mut n = 0;
    while get%[1]d(t, k + n) >= 0 && n < %[2]d {
        n += 1;
    }
    n
}
`, `pub fn resize%[1]d(t: &mut Table%[1]d) {
    let mut big = Table%[1]d { slots: vec![0; 2 * t.slots.len() + %[2]d], used: 0 };
    for &k in &t.slots {
        if k != 0 {
            put%[1]d(&mut big, k);
        }
    }
    *t = big;
}
`, `pub fn checksum%[1]d(t: &Table%[1]d) -> i64 {
    let mut s = %[2]d;
    for &k in &t.slots {
        s = (s * 31 + k + probe%[1]d(t, k)) & 0xffffff;
    }
    s
}
`, `pub fn remove%[1]d(t: &mut Table%[1]d, k: i64) -> bool {
    let j = get%[1]d(t, k);
    if j < 0 {
        return false;
    }
    t.slots[j as usize] = 0;
    t.used -= 1;
    true
}
`, `pub fn has%[1]d(t: &Table%[1]d, k: i64) -> bool {
    get%[1]d(t, k) >= 0 || probe%[1]d(t, k) > %[2]d
}
`, `pub fn clear%[1]d(t: &mut Table%[1]d) {
    for s in t.slots.iter_mut() {
        *s = 0;
    }
    t.used = 0;
    if checksum%[1]d(t) != %[2]d {
        resize%[1]d(t);
    }
%[4]s}
`}},
}
