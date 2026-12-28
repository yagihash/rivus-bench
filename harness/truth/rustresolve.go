package truth

// The resolver of the Rust truth (the input-hash group `calls`, see inputs.go): what classifies an observed edge as explicit or implicit and
// which kind claims it. It was split out of rust.go; the code has changed since.

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/yagihash/rivus-bench/harness/gen"
)

// rustConstructs says, for each kind of implicit call a row may list, whether the source at the site is the
// construct that makes it: pre is the line before the site, text the line from it. A kind is added here with
// the template that needs it, together with the static resolution it needs (std only, from the template's own
// source; a site that cannot be read fails instead of being guessed).
//
// The three `for` kinds: the site is the iterable of the loop, `for PAT in <site>`, where the frame of the
// desugared loop makes the calls (checked on the toolchain: into_iter and next of a type written in the fixture have
// no std frame between them and the loop, so they have no `via`); the cause is the loop, so stmt is its `for`
// keyword. An iterator of std that calls a fixture function (`m.map(double)`) runs it from std's `Iterator::next`,
// which the loop called: `via: "std"` and `via_syntax: "for-iteration"`, since the source calls no API for it.
var rustConstructs = map[string]func(pre, text string, e Edge) bool{
	"fmt": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustCalleeIs(e, "fmt") && rustFmtMacros[rustMacro(text)]
	},
	"clone": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustCalleeIs(e, "clone") && rustMacro(text) == "vec"
	},
	"macro-eq": func(_, text string, e Edge) bool {
		m := rustMacro(text)
		return e.Via == "" && rustCalleeIs(e, "eq") && (m == "assert_eq" || m == "assert_ne")
	},
	"thread-spawn": func(pre, text string, e Edge) bool {
		return e.Via == "std" && rustSpawnRe.MatchString(text) && !rustScopedRe.MatchString(pre)
	},
	"thread-scope": func(pre, text string, e Edge) bool {
		// a scoped child (`s.spawn(f)`), or the closure that `scope(|s| ..)` itself runs
		return e.Via == "std" && (rustSpawnRe.MatchString(text) && rustScopedRe.MatchString(pre) || rustScopeRe.MatchString(text) && !rustScopedRe.MatchString(pre))
	},
	"for-into-iter": func(pre, _ string, e Edge) bool {
		return e.Via == "" && rustForHeaderRe.MatchString(pre) && rustCalleeIs(e, "into_iter")
	},
	"for-next": func(pre, _ string, e Edge) bool {
		return e.Via == "" && rustForHeaderRe.MatchString(pre) && rustCalleeIs(e, "next")
	},
	"for-iter-callback": func(pre, _ string, e Edge) bool { return e.Via == "std" && rustForHeaderRe.MatchString(pre) },
	"drop": func(_, text string, e Edge) bool {
		if !rustCalleeIs(e, "drop") {
			return false
		}
		if e.Via == "std" { // the value was moved into std's drop: `drop(x)`
			return rustDropCallRe.MatchString(text)
		}
		return e.Via == "" && (rustDropEndRe.MatchString(text) || rustDropAssignRe.MatchString(text))
	},
	// std's `alloc` / `dealloc` call of the `#[global_allocator]` static: the site is the line of the fixture that allocates (`Box::new(..)`) or frees
	// (`drop(x)`); the probe skips the shim that the attribute generates at the static
	"alloc": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustCalleeIs(e, "alloc") && rustBoxNewRe.MatchString(text)
	},
	"dealloc": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustCalleeIs(e, "dealloc") && rustDropCallRe.MatchString(text)
	},
	// a call that the transcriber of a `#[collapse_debuginfo(yes)]` macro writes: the backtrace has the invocation, `name!(`, as its position
	"macro-expansion": func(_, text string, e Edge) bool { return e.Via == "" && rustMacroInvocationRe.MatchString(text) },
	// a call made by the code that a derive *macro* of a crate of the fixture returned: the tokens have the span of the call site, which is the macro's name in the derive list
	"proc-macro-derive": func(pre, text string, e Edge) bool {
		return e.Via == "" && rustProcDeriveHeadRe.MatchString(pre) && rustProcDeriveNameRe.MatchString(text)
	},
	"derive": func(pre, text string, e Edge) bool {
		n, _ := rustCalleeName(e.Callee)
		tr := rustDeriveTraits[n]
		if tr == "" {
			return false
		}
		if e.Via == "std" { // `Debug`: the derived fmt hands the field to std's Formatter, which calls the field's fmt
			return rustDeriveAttrRe.MatchString(pre) && strings.HasPrefix(text, tr)
		}
		return e.Via == "" && rustDeriveFieldRe.MatchString(text)
	},
	"std-callback": func(pre, text string, e Edge) bool {
		_, ok := rustStdEntry(text)
		return e.Via == "std" && ok && !rustForHeaderRe.MatchString(pre)
	},
	// a call resolved by symbol: decided in ResolveRust, which reads the attributes of the callee's definition
	"extern-symbol": func(_, _ string, _ Edge) bool { return false },
	// a function that an `asm!` block calls with its `call` instruction (`sym f` operand): the backtrace position is the start of the macro
	"asm-call":   func(_, text string, e Edge) bool { return e.Via == "" && rustAsmRe.MatchString(text) },
	"async-poll": func(_, text string, e Edge) bool { return e.Via == "" && rustPollRe.MatchString(text) },
	"await-poll": func(_, text string, e Edge) bool { return e.Via == "" && rustAwaitRe.MatchString(text) },
	"try-from": func(_, text string, e Edge) bool {
		return e.Via == "std" && rustTryRe.MatchString(text) && rustCalleeIs(e, "from")
	},
}

// rustBoxNewRe matches the text from the site of an allocation that std makes through the global allocator: `Box::new(`.
var rustBoxNewRe = regexp.MustCompile(`^Box::new\s*\(`)

// rustOpKind is a kind of implicit call that an operator on a type of the fixture makes (§3): the std::ops or std::cmp
// impl of the fixture is called, with no function of std between it and the expression, or with the provided method
// of std between them (`a < b` calls std's provided `PartialOrd::lt`, which calls the `partial_cmp` of the fixture: the call
// is `via: "std"`). The site the backtrace gives is the start of the expression, the left operand; the cause is the operator, so
// stmt is its column. Only the shape of the source is read: re matches the text from the site and its group 1 is the operator;
// callee is the name of the method (or, with `|`, one of the methods) that the operator calls in a fixture impl (what the row's impl writes, not the std method that
// the operator is defined by: `<` is read as `partial_cmp`, the only method of PartialOrd that the fixtures write).
// via_syntax is the name of the syntax: the source calls no API for the call.
type rustOpKind struct {
	syntax string
	re     *regexp.Regexp
	callee map[string]string
}

// rustOperand is the left operand of an operator expression in a template: a variable or a field of one, which may sit in parentheses (`(x == y) as i64`).
const rustOperand = `^\(*\w+(?:\.\w+)*\s*`

var rustOpKinds = map[string]rustOpKind{
	"op-binary": {"binary-operator", regexp.MustCompile(rustOperand + `(<<|>>|[-+*/%&|^])\s*[\w(]`),
		map[string]string{"+": "add", "-": "sub", "*": "mul", "/": "div", "%": "rem", "&": "bitand", "|": "bitor", "^": "bitxor", "<<": "shl", ">>": "shr"}},
	"op-compound": {"compound-assignment", regexp.MustCompile(rustOperand + `(<<=|>>=|[-+*/%&|^]=)\s*[\w(]`),
		map[string]string{"+=": "add_assign", "-=": "sub_assign", "*=": "mul_assign", "/=": "div_assign", "%=": "rem_assign", "&=": "bitand_assign", "|=": "bitor_assign", "^=": "bitxor_assign", "<<=": "shl_assign", ">>=": "shr_assign"}},
	"op-unary": {"unary-operator", regexp.MustCompile(`^([-!])\w`), map[string]string{"-": "neg", "!": "not"}},
	// `*w` calls deref, or deref_mut when it is assigned to (the source does not tell them apart, the callee does)
	"op-deref": {"deref-operator", regexp.MustCompile(`^\(*(\*)\w`), map[string]string{"*": "deref|deref_mut"}},
	// `b[i]` calls index, or index_mut when it is assigned to; the site the backtrace gives is the `[` (checked on the toolchain), which is the cause
	"op-index": {"index-operator", regexp.MustCompile(`^(\[)\s*[\w(]`), map[string]string{"[": "index|index_mut"}},
	// `w.f` and `w.m()` where w is a fixture type that derefs to the type with the field or method: the deref call is made at the start of the expression, the cause is the `.`
	"auto-deref": {"auto-deref", regexp.MustCompile(`^\w+(\.)\w+`), map[string]string{".": "deref|deref_mut"}},
	"op-comparison": {"comparison-operator", regexp.MustCompile(rustOperand + `(==|!=|<=|>=|<|>)\s*[\w(]`),
		map[string]string{"==": "eq", "!=": "eq", "<": "partial_cmp", "<=": "partial_cmp", ">": "partial_cmp", ">=": "partial_cmp"}},
}

func init() {
	for k, o := range rustOpKinds {
		rustConstructs[k] = func(_, text string, e Edge) bool {
			m := o.re.FindStringSubmatch(text)
			if m == nil {
				return false
			}
			for _, name := range strings.Split(o.callee[m[1]], "|") {
				if rustCalleeIs(e, name) {
					return true
				}
			}
			return false
		}
	}
}

// rustDeriveTraits maps the method that the code of `#[derive(T)]` calls on a field of a type of the fixture to T. The code is
// written by the compiler, has no probe and is no fixture function, so the call is seen from the position that the generated code
// carries (checked on the toolchain): the field (`id: Id,`) for `Clone` and `PartialEq`, with no `via`, and the `Debug` of the
// attribute for `Debug`, with `via: "std"` (the derived `fmt` calls std's `Formatter::debug_struct_field1_finish`, which calls
// the field's `fmt`). The cause is the trait in `#[derive(..)]`, which is stmt; the source calls no API, so there is no `via_entry`.
// `partial_cmp`, `cmp`, `hash` and `default` are the methods of `PartialOrd`, `Ord`, `Hash` and `Default`, which read like `clone` and `eq`
// (`OuterAttribute#derive` has `default`).
var rustDeriveTraits = map[string]string{"clone": "Clone", "eq": "PartialEq", "fmt": "Debug", "partial_cmp": "PartialOrd", "cmp": "Ord", "hash": "Hash", "default": "Default"}

var (
	rustDeriveFieldRe = regexp.MustCompile(`^\w+\s*:\s*\S`)
	rustDeriveAttrRe  = regexp.MustCompile(`#\[(?:derive|cfg_attr\(.*,\s*derive)\([^)]*$`) // a derive, or the derive of a cfg_attr (an inactive one has no call at its site)
	rustItemRe        = regexp.MustCompile(`^\s*(?:pub\s+)?(?:struct|enum)\b`)
)

// rustCfgAttrRe matches the start of a `cfg_attr(` attribute; rustDeriveListRe the `derive(..)` list that follows the predicate.
var (
	rustCfgAttrRe    = regexp.MustCompile(`^#\[cfg_attr\(`)
	rustDeriveListRe = regexp.MustCompile(`^\s*derive\(([^)]*)\)`)
)

// rustCfgTrue evaluates a cfg predicate of the vocabulary the fixtures use: `true`, `false`, `debug_assertions` (the
// fixtures are built in debug), and `all`/`any`/`not` of them. ok is false for any other predicate (a target or a feature), which a
// fixture never uses: the take then does not find the derive and fails.
func rustCfgTrue(pred string) (val, ok bool) {
	pred = strings.TrimSpace(pred)
	switch pred {
	case "true", "debug_assertions":
		return true, true
	case "false":
		return false, true
	}
	open := strings.IndexByte(pred, '(')
	if open < 0 || !strings.HasSuffix(pred, ")") {
		return false, false
	}
	name, args := strings.TrimSpace(pred[:open]), rustSplitTop(pred[open+1:len(pred)-1])
	var vals []bool
	for _, a := range args {
		v, ok := rustCfgTrue(a)
		if !ok {
			return false, false
		}
		vals = append(vals, v)
	}
	switch name {
	case "not":
		return len(vals) == 1 && !vals[0], len(vals) == 1
	case "all":
		r := true
		for _, v := range vals {
			r = r && v
		}
		return r, true
	case "any":
		r := false
		for _, v := range vals {
			r = r || v
		}
		return r, true
	}
	return false, false
}

// rustSplitTop splits s at the commas that are not inside parentheses.
func rustSplitTop(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	if strings.TrimSpace(s[start:]) != "" {
		parts = append(parts, s[start:])
	}
	return parts
}

// rustDeriveStmt finds the `T` of the `#[derive(..., T, ...)]` above the struct or enum whose field is on line (1-based): its line and column.
// A `#[cfg_attr(pred, derive(..., T, ...))]` counts when `pred` holds (rustCfgTrue); one whose predicate is false, or not of that
// vocabulary, is not the derive.
func rustDeriveStmt(lines []string, line int, tr string) (int, int, bool) {
	re := regexp.MustCompile(`\b` + tr + `\b`)
	i := line - 1 // the item may be on the line of the field (`struct S { v: T }`)
	for ; i >= 0 && !rustItemRe.MatchString(lines[i]); i-- {
	}
	for i--; i >= 0 && strings.HasPrefix(strings.TrimSpace(lines[i]), "#["); i-- {
		ln := strings.TrimSpace(lines[i])
		off := rustIndent(lines[i])
		list := ""
		switch {
		case strings.HasPrefix(ln, "#[derive("):
			list = ln[len("#[derive("):]
			off += len("#[derive(")
		case rustCfgAttrRe.MatchString(ln):
			rest := ln[len("#[cfg_attr("):]
			parts := rustSplitTop(rest[:strings.LastIndexByte(rest, ')')+1])
			if len(parts) < 2 {
				continue
			}
			if v, ok := rustCfgTrue(parts[0]); !ok || !v {
				continue
			}
			j := len("#[cfg_attr(") + len(parts[0]) + 1
			m := rustDeriveListRe.FindStringSubmatchIndex(ln[j:])
			if m == nil {
				continue
			}
			list, off = ln[j+m[2]:j+m[3]], off+j+m[2]
		default:
			continue
		}
		if m := re.FindStringIndex(list); m != nil {
			return i + 1, off + m[0] + 1, true
		}
	}
	return 0, 0, false
}

// rustPollRe matches the text from the site of a `Future::poll` that the fixture's own executor calls (`async-poll`): the callee is the body of an
// async fn or block, which the compiler turns into a future and which runs from its first statement at the first poll. Std's
// `Pin` forwarding sits between the call and the body, and its frames are skipped as glue, so the call has no `via`; the source
// writes `poll(`, the site, and that call is the cause (no stmt). A later poll of a body that is suspended resumes it in the middle: it
// is no call edge (a body's probe is its first statement), so a body appears once however often it is polled.
var rustPollRe = regexp.MustCompile(`^poll\s*\(`)

// rustAwaitRe matches the text from the site of an `.await` (`await-poll`): the awaiting body polls the future, which is the `poll` of a
// future written in the fixture or the body of another async fn or block. The site the backtrace gives is the `await` keyword
// (after the dot), the cause is that same expression (no stmt), and the call has no `via` (the body calls it itself, the glue
// is skipped). A future that is polled again after `Pending` is the same edge at the same site.
var rustAwaitRe = regexp.MustCompile(`^await\b`)

// rustStdCallbackRe matches the call of a std function at a site: the method name the backtrace gives as the column, from the
// start of the name.
var rustStdCallbackRe = regexp.MustCompile(`^(?:\w+::)*(\w+)\s*(?:::<[^()]*>)?\s*\(`)

func rustStdEntry(text string) (string, bool) {
	m := rustStdCallbackRe.FindStringSubmatch(text)
	if m == nil {
		return "", false
	}
	entry, ok := rustStdEntries[m[1]]
	return entry, ok
}

// rustDropEndRe matches the text from the site of a `Drop::drop` that drop glue calls (checked on the toolchain, also while a
// panic unwinds): the frame above the glue is the fixture function at the end of the scope that owned the value, with no std
// frame between (no `via`). The site is the closing `}` of the block or function (locals, parameters, fields, and the
// temporaries of an `if let` condition, which end at the `}` of the then block), or the `;` that ends the statement
// whose temporary it is. The temporary of the tail expression of a block (no `;`) ends at the last character of the expression,
// which is the last one on its line. The cause is that end, which is the site: `stmt` is the site. The call has no
// `via` (the caller is the fixture), so no `via_syntax` is written (the writer writes it with `via` only): the kind and the position tell it.
var rustDropEndRe = regexp.MustCompile(`^(?:[};]|\S$)`)

// rustCoreMemUseRe matches a `use` that brings `core`'s module `mem` into scope (`use core::mem;`, `use core::{mem, ..}`,
// `use core::mem::{self, ..}`): a `mem::drop(x)` in its module is core's. `use core::mem::swap;` does not bring `mem`.
var rustCoreMemUseRe = regexp.MustCompile(`(?m)^\s*use\s+(?:::)?core::(?:mem\s*;|mem::\{[^}]*\bself\b|\{[^}]*\bmem\s*[,}])`)

// rustCoreDropUseRe matches a `use` that brings `core`'s function `drop` into scope (`use core::mem::drop;`, `use core::mem::{.., drop}`,
// `use core::{.., mem::drop}`): a bare `drop(x)` in its module is core's, not the prelude's. `use core::mem;` leaves bare `drop` the prelude's.
var rustCoreDropUseRe = regexp.MustCompile(`(?m)^\s*use\s+(?:::)?core::(?:mem::(?:drop\b|\{[^}]*\bdrop\b)|\{[^}]*\bmem::drop\b)`)

var rustModOpenRe = regexp.MustCompile(`\bmod\s+\w+\s*$`)

// rustModuleText is the text of the innermost `mod name { .. }` of src that holds the offset off (the whole source at the top level),
// with the bodies of the modules nested in it blanked out: a `use` is read in the module it is written in. The limits: a `use` inside a
// function body counts for its module, and `use super::*` / `pub use` re-exports are not followed. Comments, strings (raw ones too) and char literals are skipped when matching braces.
func rustModuleText(src string, off int) string {
	type span struct{ start, end int }
	var mods []span
	srcB := []byte(src)
	var stack []int // the start of each open block, -1 for a block that is no module
	for i := 0; i < len(src); i++ {
		switch c := src[i]; {
		case strings.HasPrefix(src[i:], "//"):
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case strings.HasPrefix(src[i:], "/*"):
			if k := strings.Index(src[i+2:], "*/"); k >= 0 {
				i += k + 3
			} else {
				i = len(src)
			}
		case c == '"' || c == '\'' || c == 'r':
			if n := gen.SkipRustLiteral(srcB, i); n > i {
				i = n - 1
			}
		case c == '{':
			start := -1
			if ls := strings.LastIndexByte(src[:i], '\n') + 1; rustModOpenRe.MatchString(src[ls:i]) {
				start = i + 1
			}
			stack = append(stack, start)
		case c == '}' && len(stack) > 0:
			if st := stack[len(stack)-1]; st >= 0 {
				mods = append(mods, span{st, i})
			}
			stack = stack[:len(stack)-1]
		}
	}
	in := span{0, len(src)}
	for _, m := range mods {
		if m.start <= off && off < m.end && m.end-m.start < in.end-in.start {
			in = m
		}
	}
	b := []byte(src[in.start:in.end])
	for _, m := range mods {
		if m.start > in.start && m.end <= in.end {
			for i := m.start - in.start; i < m.end-in.start; i++ {
				if b[i] != '\n' {
					b[i] = ' '
				}
			}
		}
	}
	return string(b)
}

// rustDropEntry is the path of std's `drop` as the source spells it at the site (offset off of src): `core::mem::drop(x)` and
// `::core::mem::drop(x)` are `core::mem::drop`; `mem::drop(x)` is when its module has a `use core::mem..` that brings `mem` (rustCoreMemUseRe), and a
// bare `drop(x)` is only when its module has a `use` of `core::mem::drop` (rustCoreDropUseRe); otherwise (the prelude's `drop(x)`, `std::mem::drop(x)`) it is `std::mem::drop`.
func rustDropEntry(src string, off int, text string) string {
	t := strings.TrimPrefix(text, "::")
	switch {
	case strings.HasPrefix(t, "core::"):
		return "core::mem::drop"
	case strings.HasPrefix(t, "std::"):
	case strings.HasPrefix(t, "mem::"):
		if rustCoreMemUseRe.MatchString(rustModuleText(src, off)) {
			return "core::mem::drop"
		}
	case rustCoreDropUseRe.MatchString(rustModuleText(src, off)):
		return "core::mem::drop"
	}
	return "std::mem::drop"
}

// rustSiteOffset is the byte offset in the source of the 1-based line and column (lines is the source split at \n).
func rustSiteOffset(lines []string, line, col int) int {
	off := col - 1
	for _, l := range lines[:line-1] {
		off += len(l) + 1
	}
	return off
}

// rustDropAssignRe matches the text from the site of the `Drop::drop` of the old value of an assignment `place = new`
// (checked on the toolchain): the site is the start of the assignment, the place (a variable or a field of one), and the
// cause is the same position. Only `=` is read: `==` is a comparison and a compound assignment has an operator before the `=`.
var rustDropAssignRe = regexp.MustCompile(`^\w+(?:\.\w+)*\s*=[^=]`)

// rustDropCallRe matches the text from the site of an explicit drop: `drop(x)` of the prelude, or the path of std's
// `mem::drop`. The value goes into std's function, which ends its scope: `via: "std"`, and the source calls an API, so the
// call has a `via_entry` (the path std documents) and no `via_syntax`. The frames of std are never read for it.
var rustDropCallRe = regexp.MustCompile(`^(?:::)?(?:(?:std|core)::)?(?:mem::)?drop\s*\(`)

// rustTryRe matches the text from the site of a `?`: the operand, which ends in `?`. The `From::from` call of `?` on a Result
// is made from std's `FromResidual::from_residual`, which the operator calls (checked on the toolchain), so it is `via: "std"`
// with `via_syntax: "try-operator"`: the source calls no API for it. The site the backtrace gives is the start of the operand, `step()?`. The cause is the `?` itself, so stmt is its column. Only an
// impl written in the fixture is a callee the probe sees: std's own conversions (the identity `From<T> for T`) are no edges.
var rustTryRe = regexp.MustCompile(`^[^?;{}"]*\?`)

// rustTryStmtRe matches the text from the site to the end of its statement (or block, or string), where a second `?` is a nested one.
var rustTryStmtRe = regexp.MustCompile(`^[^;{}"]*`)

// rustMacroInvocationRe matches the text from the site of a `macro-expansion` call: the path of the macro, `!`, and an opening delimiter. The
// source writes no call there, and the cause is the invocation itself, so stmt is the site; there is no `via` (the frames of the expansion are the fixture's).
// Only a macro of the fixture is read this way: a macro of std (`vec![`, `println!(`) is a trap row of its own, and its call is made from std.
var rustMacroInvocationRe = regexp.MustCompile(`^(?:\w+::)*\w+!\s*[(\[{]`)

// rustProcDeriveHeadRe matches the text in front of a name in a `#[derive(A, B)]` list, and rustProcDeriveNameRe the name at the site. The code that a
// procedural derive returns is made from text, so its tokens have the span of the call site and the backtrace puts its calls at the macro's name in the
// list (checked on the toolchain); the source writes no call there. The cause is the derive, which is the site. Which derive of the list is not read from the
// source: a list with two macros that generate calls is not told apart by this kind.
var (
	rustProcDeriveHeadRe = regexp.MustCompile(`#\[derive\([\w:, ]*$`)
	rustProcDeriveNameRe = regexp.MustCompile(`^\w+\s*[,)]`)
)

// rustProcDeriveAttrRe finds the `#[proc_macro_derive(Name` attributes of a crate of the fixture, and rustWriteFieldRe the `write!(f, .. self.field` that
// a derive's output writes (the output is a string in the macro's source). The formatter must be named `f`: `write!(fmt, ..)` is not found, and the
// derive's `fmt` then stays unclaimed (the take fails, it is not taken for another call).
var (
	rustProcDeriveAttrRe = regexp.MustCompile(`#\[proc_macro_derive\((\w+)`)
	rustWriteFieldRe     = regexp.MustCompile(`write!\(f,[^;]*\bself\.\w+`)
)

// rustOwnDerives returns the derives of the fixture's own crates (the `.rs` files below `pm/`) whose output writes a field of the type with `write!`,
// by the name in the derive list. The text of a derive is read from its attribute to the next one.
func rustOwnDerives(srcs map[string][]byte) map[string]bool {
	out := map[string]bool{}
	for f, b := range srcs {
		if !strings.HasPrefix(f, "pm/") || !strings.HasSuffix(f, ".rs") {
			continue
		}
		text := string(b)
		ms := rustProcDeriveAttrRe.FindAllStringSubmatchIndex(text, -1)
		for i, m := range ms {
			end := len(text)
			if i+1 < len(ms) {
				end = ms[i+1][0]
			}
			if rustWriteFieldRe.MatchString(text[m[1]:end]) {
				out[text[m[2]:m[3]]] = true
			}
		}
	}
	return out
}

// rustDeriveWritesField: `proc-macro-derive` also claims the `fmt` of a field that the output of the fixture's own derive writes with `write!`: std's
// `write` calls it, and the backtrace puts it at the derive's name in the list, like the derive's own calls (`via: std`). Narrow: the site is a name in a
// `#[derive(..)]` list, that name is a derive of the fixture's crate whose output writes a field, and the callee is `fmt`.
func rustDeriveWritesField(own map[string]bool, pre, text string, e Edge) bool {
	if e.Via != "std" || !rustCalleeIs(e, "fmt") || !rustProcDeriveHeadRe.MatchString(pre) {
		return false
	}
	m := rustProcDeriveNameRe.FindString(text)
	return m != "" && own[strings.TrimRight(strings.TrimRight(m, ",)"), " ")]
}

// rustMacroRe matches a std macro at the site of an implicit call that the macro makes (§3): the backtrace gives the start of
// the invocation (`println!`, or `std::println!`), the cause and the site at once. Group 1 is the macro's name.
var rustMacroRe = regexp.MustCompile(`^(?:std::)?(\w+)!`)

// rustMacro is the name of the macro invocation at the start of the text, or "".
func rustMacro(text string) string {
	if m := rustMacroRe.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// rustFmtMacros are the std macros that format through the `Display::fmt` / `Debug::fmt` of a fixture type. `assert_eq!` and
// `assert_ne!` format both sides on a difference; `assert!` and `panic!` format their message; `dbg!` formats the value.
var rustFmtMacros = map[string]bool{"print": true, "println": true, "eprint": true, "eprintln": true, "format": true, "write": true,
	"writeln": true, "panic": true, "dbg": true, "assert": true, "assert_eq": true, "assert_ne": true}

// The thread traps (§2.7) call `std::thread::spawn` and `std::thread::scope`; the take's copy calls the harness wrappers
// instead (harness/wrap). The wrapper records the spawn site, since a child's backtrace ends in std's thread entry: the child's
// first call has `via: std` and the site is the start of the path or method name, `std::thread::spawn(child)` of
// `std::thread::spawn(child)` or `spawn(child)` of `s.spawn(child)`, where `s` is the scope handle.
var (
	rustSpawnRe  = regexp.MustCompile(`^(?:std::thread::)?spawn\s*\(`)
	rustScopedRe = regexp.MustCompile(`\w\.$`)
	rustScopeRe  = regexp.MustCompile(`^(?:std::thread::)?scope\s*\(`)
)

// rustForHeaderRe matches the text in front of the iterable of a `for` loop on its line.
var rustForHeaderRe = regexp.MustCompile(`\bfor\b[^;{}]*\bin\s+$`)

func rustCalleeIs(e Edge, name string) bool {
	n, ok := rustCalleeName(e.Callee)
	return ok && n == name
}

// rustCallRe returns the regexp of the call of a callee named name at the start of the text of a
// site: `name(`, `name::<T>(`, with the path of a call written in full in front of it. The column
// the backtrace gives is the start of the callee's name (see the header of harness/rt/rust/src/rt.rs), which for a path
// call may be the start of the path, and for a qualified path (`<Dog as Named>::name(`) the `<`. The type of a qualified path and the
// arguments of a turbofish may have parentheses (`<(A, B) as Trait>::f(`, `f::<(A, B)>(`); they are read up to the `>` that is followed by `::` or `(`.
func rustCallRe(name string) *regexp.Regexp {
	return regexp.MustCompile(`^(?:(?:\w+|<[^;{}]*?>)::)*` + regexp.QuoteMeta(name) + `\s*(?:::<[^;{}]*?>)?\s*\(`)
}

// rustFnPointerCall tells whether the text at a site is a call `f(` through a variable that an earlier line of the fixture binds
// to the callee (`let f: fn(i32) -> i32 = name;`, or a later `f = name;`: a pointer that holds either of two functions has an edge to each) or that is a parameter of the enclosing function.
// The call is written in the source as a call (explicit, §3); that the variable is the function item is read from its `let`, so a
// call that the source does not show as one (`for x in make()`) is not taken for it. The limits: the `let` form is tied to the callee by
// name, but a parameter is not (the function it holds is what the caller passes, which this function alone does not show), so the
// call of a parameter is explicit whatever its callee is; and the parameter is looked for in the signature of the nearest `fn`
// above the site, which may span several lines (up to its `{` or `;`), so a closure or nested fn between the two is read as the enclosing one.
// A `let` written over several lines is joined up to its first `;`, so an `if` arm that holds a statement (`{ g(); fl_inc }`) ends
// the join early and is not read: that only misses a match (the take then fails loudly), it is not unsound.
func rustFnPointerCall(before []string, text, name string) bool {
	m := rustFnPtrCallRe.FindStringSubmatch(text)
	if m == nil {
		return false
	}
	bind := regexp.MustCompile(`(?:\blet\s+(?:mut\s+)?|^\s*)` + m[1] + `\b[^=;]*=\s*(?:if\b[^;]*?\{\s*(?:\w+::)*` + regexp.QuoteMeta(name) + `\s*\}|(?:\w+::)*` + regexp.QuoteMeta(name) + `\s*;)`)
	start := regexp.MustCompile(`^\s*let\s+(?:mut\s+)?` + m[1] + `\b`)
	for i, l := range before {
		if bind.MatchString(l) {
			return true
		}
		if start.MatchString(l) && !strings.Contains(l, ";") { // a binding written over several lines: read it as one statement, up to its `;`
			stmt := l
			for k := i + 1; k < len(before) && !strings.Contains(stmt, ";"); k++ {
				stmt += "\n" + before[k]
			}
			if bind.MatchString(stmt) {
				return true
			}
		}
	}
	return rustParamOf(before, m[1])
}

// rustParamOf tells whether name is a parameter of the nearest `fn` above the site, which may span several lines (up to its `{` or `;`),
// so a closure or nested fn between the two is read as the enclosing one, or a parameter of a closure above it (`|a, next: T|`, typed or not,
// see rustClosureParamOf).
func rustParamOf(before []string, name string) bool {
	name = regexp.QuoteMeta(name)
	param := rustRe(`[(,]\s*(?:mut\s+)?` + name + `\s*:`)
	for i := len(before) - 1; i >= 0; i-- {
		if rustFnLineRe.MatchString(before[i]) {
			sig := ""
			for k := i; k < len(before); k++ {
				sig += before[k] + "\n"
				if strings.ContainsAny(before[k], "{;") {
					break
				}
			}
			if param.MatchString(sig) {
				return true
			}
			break
		}
	}
	return rustClosureParamOf(before, name)
}

// rustClosureHeadRe is the parameter list of a closure: its `|..|` after a token that can start an expression (`(`, `,`, `=`, `{`, `move`, `return`
// or the start of a line), so that a bitwise or between two operands is not read as one.
var rustClosureHeadRe = regexp.MustCompile(`(?:^|[(,={]|\bmove|\breturn)\s*\|([^|]*)\|`)

// rustClosureParamOf tells whether name is a parameter of a closure written above the site: the text between its `|` has, at the top level,
// a pattern `name`, `mut name`, `&name` or `name: T`. As for the other bindings, the scope is not tracked: a closure above counts.
func rustClosureParamOf(before []string, name string) bool {
	text := strings.Join(before, "\n")
	pat := rustRe(`^\s*(?:&\s*)*(?:mut\s+)?` + regexp.QuoteMeta(name) + `\s*(?::.*)?$`)
	for _, m := range rustClosureHeadRe.FindAllStringSubmatch(text, -1) {
		depth, from := 0, 0
		for i := 0; i <= len(m[1]); i++ {
			if i < len(m[1]) {
				switch m[1][i] {
				case '<', '(', '[':
					depth++
				case '>', ')', ']':
					if i == 0 || m[1][i-1] != '-' { // not the arrow of a `fn(..) -> T` type
						depth--
					}
				}
				if m[1][i] != ',' || depth != 0 {
					continue
				}
			}
			if pat.MatchString(m[1][from:i]) {
				return true
			}
			from = i + 1
		}
	}
	return false
}

// rustUseAliasCall tells whether the text at a site is a call `alias(` of a name that an earlier line of the fixture brings in with
// `use path::name as alias;`: the source writes the alias, the backtrace has the function's own name.
func rustUseAliasCall(before []string, text, name string) bool {
	m := rustFnPtrCallRe.FindStringSubmatch(text)
	if m == nil {
		return false
	}
	bind := regexp.MustCompile(`^\s*use\s+(?:\w+::)*` + regexp.QuoteMeta(name) + `\s+as\s+` + m[1] + `\s*;`)
	for _, l := range before {
		if bind.MatchString(l) {
			return true
		}
	}
	return false
}

// rustIndexRe is one index `[..]` in the head of a value call. An index that holds another (`hs[v[0]].f(`) is not read: the head
// regexps of rustValueCallRes stop at the first `]`, do not match, and the site stays implicit, so the take fails loudly (TestRustValueCallNestedIndex).
var rustIndexRe = regexp.MustCompile(`\s*\[[^\]]*\]`)

var rustFnLineRe = regexp.MustCompile(`\bfn\s+\w+`)

var rustFnPtrCallRe = regexp.MustCompile(`^(\w+)\s*\(`)

// rustValueCallRes are the heads of a call through a value, at the start of the text of a site: `f(`, `a.b(`, `(a.b)(` and `(*a)(`
// (group 1 is the path), `a[i](` and `(a[i].f)(` (the path ends in the field), and `(a.f.take().unwrap())(` (a chain of `take`, `unwrap`, `as_ref` and `clone` with no
// arguments on the path: the path is still the value, the chain only takes it out of its `Option` or `Box`; any other method may change the value, so it is not read).
var rustValueCallRes = []*regexp.Regexp{
	regexp.MustCompile(`^(\w+(?:\.\w+)*)\s*\(`),
	regexp.MustCompile(`^\(\s*\*?\s*(\w+(?:\.\w+)*)\s*\)\s*\(`),
	regexp.MustCompile(`^(\w+(?:\.\w+)*)\s*\[[^\]]*\]\s*\(`),
	regexp.MustCompile(`^\(\s*\*?\s*(\w+(?:\.\w+)*\s*\[[^\]]*\](?:\.\w+)+)\s*\)\s*\(`),                       // `(hs[0].f)(`: a field of an element
	regexp.MustCompile(`^\(\s*(\w+(?:\.\w+)*)(?:\s*\.\s*(?:take|unwrap|as_ref|clone)\s*\(\s*\))+\s*\)\s*\(`), // `(s.f.take().unwrap())(`: a chain of `take`, `unwrap`, `as_ref` and `clone` (no arguments) on a value or field
}

// rustValueCall tells whether the text at a site is a call whose head is a value that the source binds: a variable that a `let` binds
// to a closure (or gives a type with `fn(`, `Fn`), a `for` pattern variable, a parameter, or a field whose type is a closure, `Box<dyn Fn..>`
// or `fn(..)`. `f(x)`, `(self.f)(x)`, `(*f)(x)` and `fs[i](x)` are written in the source as calls, so they are explicit whatever function the
// value holds (SPEC §3); the closure has no name to look for (its id is `fixture.rs:L:C closure`) and a function item that the value holds
// is not the name the source writes. before is the source above the site, and pre the text of its line in front of it.
// A closure that std calls is reached through `via: "std"` and never takes this path.
func rustValueCall(files map[string][]string, before []string, pre, text string, closure bool) bool {
	for _, re := range rustValueCallRes {
		m := re.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		path := strings.Split(rustIndexRe.ReplaceAllString(m[1], ""), ".") // `hs[a.b].f` is `hs.f`: a dot in an index is not a field
		if len(path) > 1 {                                                 // a field: its declaration, in any file of the fixture
			return rustFieldIsFn(files, path[len(path)-1])
		}
		ctx := append(before[:len(before):len(before)], pre)
		return rustVarIsValue(ctx, path[0], closure) || rustBoundToFnResult(files, ctx, path[0])
	}
	return false
}

// rustValueCallee tells whether a callee can be what a value holds: a closure, or a function declared outside an `impl` or `trait` block
// (the id has the bare name, so the declaration is read: the nearest line above it with less indentation). A method (`add` of `impl Add`,
// `deref`, `fmt`) at a site that starts with a value's call (`f(a) + b`) is made by an operator or another construct, not by that call, so
// it stays implicit and an implicit kind has to claim it.
func rustValueCallee(files map[string][]string, callee string) bool {
	if rustClosureIDRe.MatchString(callee) {
		return true
	}
	m := calleeAtRe.FindStringSubmatch(callee)
	if m == nil {
		return false
	}
	lines := files[m[1]]
	l, _ := strconv.Atoi(m[2])
	if l < 1 || l > len(lines) {
		return false
	}
	in := rustIndent(lines[l-1])
	for i := l - 2; i >= 0 && in > 0; i-- {
		if strings.TrimSpace(lines[i]) == "" || rustIndent(lines[i]) >= in {
			continue
		}
		return !rustImplLineRe.MatchString(rustBlockHeader(lines, i))
	}
	return true
}

// rustIndent is the width of the leading spaces and tabs of a line.
func rustIndent(s string) int { return len(s) - len(strings.TrimLeft(s, " \t")) }

// rustWhereRe matches a line that starts with the keyword `where` (not a name such as `wherever`).
var rustWhereRe = regexp.MustCompile(`^where\b`)

// rustBlockHeader returns the line that opens the block whose opener is lines[i]: when the `{` is on a line of its own (after a `where`
// clause), the header is the nearest line above it at the same indentation that is not the `where` of that clause.
func rustBlockHeader(lines []string, i int) string {
	if strings.TrimSpace(lines[i]) != "{" {
		return lines[i]
	}
	in := rustIndent(lines[i])
	for k := i - 1; k >= 0; k-- {
		t := strings.TrimSpace(lines[k])
		if t == "" || rustIndent(lines[k]) > in || rustWhereRe.MatchString(t) {
			continue
		}
		return lines[k]
	}
	return lines[i]
}

// rustImplLineRe is the header of an `impl` or `trait` block, with the modifiers that can come before the keyword.
var rustImplLineRe = regexp.MustCompile(`^\s*(?:(?:pub(?:\([^)]*\))?|unsafe|default|auto)\s+)*(?:impl|trait)\b`)

// rustFieldIsFn tells whether a struct declares a field called name of a closure, `Box<dyn Fn..>` or `fn(..)` type: the type has `fn(` or
// `Fn`, or is a type parameter bound by `Fn` (`F` with `F: Fn(..)`).
func rustFieldIsFn(files map[string][]string, name string) bool {
	field := rustRe(`^\s*(?:pub(?:\([^)]*\))?\s+)?` + regexp.QuoteMeta(name) + `\s*:\s*(.*?),?\s*$`)
	for _, lines := range files {
		for _, l := range lines {
			m := field.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			if rustFnTypeRe.MatchString(m[1]) || rustAliasIsFn(files, m[1]) {
				return true
			}
			if rustTypeParamRe.MatchString(m[1]) && rustRe(`\b`+m[1]+`\s*:\s*(?:\w+\s*\+\s*)*Fn`).MatchString(strings.Join(lines, "\n")) {
				return true
			}
		}
	}
	return false
}

// rustAliasIsFn tells whether a field type is a name (`Factory`, `Loader<V>`) that a `type Name<..> = ..;` of the fixture makes a closure,
// `Box<dyn Fn..>` or `fn(..)` type: a field of such a type is called as `(self.f)(x)` like one that writes the type out.
func rustAliasIsFn(files map[string][]string, typ string) bool {
	m := rustTypeNameRe.FindStringSubmatch(typ)
	if m == nil {
		return false
	}
	alias := rustRe(`(?m)^\s*(?:pub(?:\([^)]*\))?\s+)?type\s+` + m[1] + `\b[^=;]*=([^;]*);`)
	for _, lines := range files {
		if am := alias.FindStringSubmatch(strings.Join(lines, "\n")); am != nil && rustFnTypeRe.MatchString(am[1]) {
			return true
		}
	}
	return false
}

var (
	rustTypeNameRe  = regexp.MustCompile(`^(\w+)(?:<.*>)?$`)
	rustFnTypeRe    = regexp.MustCompile(`\bfn\s*\(|\bFn(?:Mut|Once)?\b`)
	rustTypeParamRe = regexp.MustCompile(`^[A-Z]\w*$`)
)

// rustVarIsValue tells whether an earlier line (or the text before the site) binds the variable name to a value that is called: a `let` that
// binds it to a closure (`= move |x| ..`, `= Box::new(|x| ..)`, `= vec![|x| ..]`) or whose type has `fn(` or `Fn`, a `for` pattern that
// binds it, or a parameter of the enclosing function. When closure is set (the observed callee is a closure), any `let` of the name counts,
// also one with a flat tuple pattern on one line (`let (set, get) = mk();`).
// The search is limited to the function that encloses the site (rustEnclosingFn); inside it the scope of a block is not tracked.
func rustVarIsValue(before []string, name string, closure bool) bool {
	before = rustEnclosingFn(before)
	qn := regexp.QuoteMeta(name)
	let := rustRe(`(?s)\blet\s+(?:mut\s+)?` + qn + `\b(.*?)=\s*(?:vec!\[|\[|Box::new\(\s*)?(?:move\s+)?(\|)?`)
	start := rustRe(`\blet\s+(?:mut\s+)?` + qn + `\b`)
	inTuple := rustRe(`\blet\s+\(\s*(?:(?:mut\s+)?\w+\s*,\s*)*(?:mut\s+)?` + qn + `\s*(?:,\s*(?:mut\s+)?\w+\s*)*,?\s*\)\s*[:=]`)
	for_ := rustRe(`\bfor\b[^;{}]*\b` + qn + `\b[^;{}]*\bin\b`)
	for i, l := range before {
		if for_.MatchString(l) || closure && inTuple.MatchString(l) {
			return true
		}
		if start.MatchString(l) {
			if closure { // the observed callee is a closure: whatever the `let` binds (`let f = maker(..);`) is that closure
				return true
			}
			stmt := l
			for k := i + 1; k < len(before) && !strings.Contains(stmt, ";") && k < i+8; k++ { // one statement, up to its `;`
				stmt += "\n" + before[k]
			}
			if m := let.FindStringSubmatch(stmt); m != nil && (m[2] != "" || rustFnTypeRe.MatchString(m[1])) {
				return true
			}
		}
	}
	return rustParamOf(before, name)
}

// rustCallHead is the head of a call in a binding, `g(`, `m::g::<T>(` or `x.g(`; group 1 is the path in front of the name (`m::`, `x.`, or empty)
// and group 2 the called name.
const rustCallHead = `((?:\w+(?:::|\.))*)(\w+)\s*(?:::<[^;{}]*?>)?\s*\(`

// rustBoundToFnResult tells whether the variable name is bound, in the function that encloses the site, to the result of a call whose
// function returns a function value (an `fn(..)` pointer, an `impl Fn`, a `Box<dyn Fn..>`, alone or inside an `Option` or a `Result`): by
// `let f = g(..)` (with `.unwrap()` or the like after it), `if let Some(f) = g(..)` (or `Ok(f)`, `while let`), or by a `Some(f) =>` arm of a
// `match g(..)` that the site is inside of. `f(x)` is written as a call, so it is explicit whatever function the value holds (SPEC §3); the
// callee is the function that `g` returned from its table, which this site alone does not show, as for a parameter (see rustFnPointerCall).
// The nearest binding of the name above the site decides: a later `let f` of another kind shadows an earlier one, and a variable bound to a
// call whose function returns no function value is not read.
func rustBoundToFnResult(files map[string][]string, before []string, name string) bool {
	before = rustEnclosingFn(before)
	qn := regexp.QuoteMeta(name)
	let := rustRe(`\blet\s+(?:(?:Some|Ok)\(\s*)?(?:mut\s+)?` + qn + `\b[^=;]*=\s*` + rustCallHead)
	anyLet := rustRe(`\blet\s+(?:(?:Some|Ok)\(\s*)?(?:mut\s+)?` + qn + `\b`)
	match := rustRe(`\bmatch\s+` + rustCallHead)
	arm := rustRe(`\b(?:Some|Ok)\(\s*(?:mut\s+)?` + qn + `\s*\)\s*=>`)
	for i := len(before) - 1; i >= 0; i-- {
		l := before[i]
		if m := let.FindStringSubmatch(l); m != nil {
			return rustReturnsFn(files, m[1], m[2])
		}
		if anyLet.MatchString(l) {
			return false // bound to something else: it shadows the bindings above
		}
		if !arm.MatchString(l) {
			continue
		}
		// the arm is open at the site when every line after it is indented deeper than the arm (the arm's own `}` or the next arm is not)
		in := rustIndent(l)
		open := true
		for _, after := range before[i+1:] {
			if strings.TrimSpace(after) != "" && rustIndent(after) <= in {
				open = false
				break
			}
		}
		for j := i; j >= 0 && open; j-- {
			if m := match.FindStringSubmatch(before[j]); m != nil && (j == i && i == len(before)-1 || j < i && rustIndent(before[j]) < in) {
				return rustReturnsFn(files, m[1], m[2])
			}
			if j < i && strings.TrimSpace(before[j]) != "" && rustIndent(before[j]) < in {
				break // the block that holds the arm is not a match on a call
			}
		}
		return false // the nearest binding is this arm, and it does not reach the site
	}
	return false
}

// rustReturnsFn tells whether a function of the fixture called name declares a return type that has a function type (`fn(`, `Fn`). The call's
// path chooses among the functions of that name: `x.g(` is a method (declared inside an `impl` or `trait`, so indented), `g(` a function of the
// module (not indented), and `m::g(` or `T::g(` either.
func rustReturnsFn(files map[string][]string, path, name string) bool {
	head := rustRe(`\bfn\s+` + regexp.QuoteMeta(name) + `\b[^(]*\(`)
	for _, lines := range files {
		src := strings.Join(lines, "\n")
		for _, m := range head.FindAllStringIndex(src, -1) {
			start := strings.LastIndex(src[:m[0]], "\n") + 1
			indented := rustIndent(src[start:]) > 0
			if (path == "" && indented) || (strings.HasSuffix(path, ".") && !indented) {
				continue
			}
			end := rustMatchClose(src, m[1]-1)
			if end < 0 {
				continue
			}
			rest := strings.TrimLeft(src[end+1:], " \t\r\n")
			if !strings.HasPrefix(rest, "->") {
				continue
			}
			if i := strings.IndexAny(rest, "{;"); i >= 0 && rustFnTypeRe.MatchString(rest[:i]) {
				return true
			}
		}
	}
	return false
}

// rustRes caches the regexps that are built from a name of the source: the same few names are looked up for every edge of a fixture.
var rustRes sync.Map

// rustRe is regexp.MustCompile with a cache.
func rustRe(pattern string) *regexp.Regexp {
	if re, ok := rustRes.Load(pattern); ok {
		return re.(*regexp.Regexp)
	}
	re := regexp.MustCompile(pattern)
	rustRes.Store(pattern, re)
	return re
}

// rustEnclosingFn returns the lines of before from the `fn` that encloses the site (the last line of before): the nearest `fn` line above
// whose block has not been closed by a line that starts with `}` at its own indentation. A binding of another function is not in scope
// at the site, and a closure is part of its function. With no such `fn` (a snippet), it returns before unchanged.
func rustEnclosingFn(before []string) []string {
	closed := map[int]bool{}
	for i := len(before) - 2; i >= 0; i-- {
		l := before[i]
		if strings.HasPrefix(strings.TrimLeft(l, " \t"), "}") {
			closed[rustIndent(l)] = true
		}
		if rustFnLineRe.MatchString(l) && !closed[rustIndent(l)] && rustOpensBlock(before, i) {
			return before[i:]
		}
	}
	return before
}

// rustOpensBlock tells whether the `fn` signature that starts at lines[i] ends in a block: the first line from i that ends with `{` comes
// before one that ends with `;` (a declaration with no body, as in a trait) or `}` (a one-line fn). The signature can span several lines, and its `{` can be on a
// line of its own after a `where` clause (the opener rustBlockHeader reads).
func rustOpensBlock(lines []string, i int) bool {
	for k := i; k < len(lines); k++ {
		t := strings.TrimSpace(lines[k])
		if strings.HasSuffix(t, ";") || strings.HasSuffix(t, "}") { // no body, or a body that closes on its own line (`fn get(&self) -> i64 { 1 }`)
			return false
		}
		if strings.HasSuffix(t, "{") {
			return true
		}
	}
	return false
}

// rustClosureIDRe is the id of a closure: its file, and the line and column of its first `|`. rustClosureIIFERe matches the text of a closure that is called where it is written.
var (
	rustClosureIDRe   = regexp.MustCompile(`^(.+):(\d+):(\d+) closure$`)
	rustClosureIIFERe = regexp.MustCompile(`^\(\s*(?:move\s+)?(\|)`)
)

// rustClosureIIFE tells whether the text at a site is a closure called where it is written, `(|x| ..)(arg)`: its first `|` is in the
// site's text, at the position of the callee id.
func rustClosureIIFE(site, pre, text string, e Edge) bool {
	iife := rustClosureIIFERe.FindStringSubmatchIndex(text)
	cm := rustClosureIDRe.FindStringSubmatch(e.Callee)
	if iife == nil || cm == nil {
		return false
	}
	l, _ := strconv.Atoi(cm[2])
	c, _ := strconv.Atoi(cm[3])
	return cm[1] == site && l == e.Line && utf8.RuneCountInString(pre)+utf8.RuneCountInString(text[:iife[2]])+1 == c
}

var rustAsmRe = regexp.MustCompile(`^asm!\(`)

// rustAsmSymRe is a `sym` operand; group 1 is the last segment of its path.
var rustAsmSymRe = regexp.MustCompile(`\bsym\s+(?:\w+::)*(\w+)\b`)

// rustAsmSym reports whether the `asm!` that starts at lines[i] (one operand per line, closed by a line that is `)` and a `;`) has a `sym name` operand.
func rustAsmSym(lines []string, i int, name string) bool {
	for ; i < len(lines); i++ {
		for _, m := range rustAsmSymRe.FindAllStringSubmatch(lines[i], -1) {
			if m[1] == name {
				return true
			}
		}
		if strings.HasPrefix(strings.TrimSpace(lines[i]), ");") {
			return false
		}
	}
	return false
}

var rustNameRe = regexp.MustCompile(`^\w+(?:::\w+)*$`)

// rustCalleeName is the name written at a call of the callee id "fixture.rs:L:C name": the last
// path segment. A callee that is no plain name (a closure) has none, and is never explicit.
func rustCalleeName(callee string) (string, bool) {
	n := callee[strings.LastIndex(callee, " ")+1:]
	if !rustNameRe.MatchString(n) {
		return "", false
	}
	return n[strings.LastIndex(n, ":")+1:], true
}

// ResolveRust classifies the observed edges (§2.3, checked both ways), as ResolveDart does. An
// edge is explicit when it has no via and the source at its position is a call of its callee. Every
// other edge is implicit: exactly one kind listed in the row must claim the source at its position;
// a listed kind that no edge uses fails.
func ResolveRust(src []byte, kinds []string, edges []Edge) ([]Resolved, error) {
	return ResolveRustFiles(map[string][]byte{"fixture.rs": src}, "fixture.rs", kinds, edges)
}

// ResolveRustFiles is ResolveRust for a fixture of several files (the combos set): srcs are the sources by path, and an edge's site is
// in srcs[e.File], or in srcs[main] when it has no File.
func ResolveRustFiles(srcs map[string][]byte, main string, kinds []string, edges []Edge) ([]Resolved, error) {
	for _, k := range kinds {
		if rustConstructs[k] == nil {
			return nil, fmt.Errorf("implicit_calls: unknown kind %q", k)
		}
	}
	all := map[string][]string{}
	for f, b := range srcs {
		all[f] = strings.Split(string(b), "\n")
	}
	var out []Resolved
	used := map[string]bool{}
	var allText strings.Builder
	for _, f := range slices.Sorted(maps.Keys(srcs)) {
		allText.Write(srcs[f])
	}
	stdNames := rustStdNamesIn(allText.String())
	macros := rustMacros(srcs)
	ownDerives := rustOwnDerives(srcs)
	for _, e := range edges {
		file := e.File
		if file == "" {
			file = main
		}
		src, lines := srcs[file], all[file]
		if src == nil {
			return nil, fmt.Errorf("%s: no source of %s", e.Callee, file)
		}
		at := fmt.Sprintf("%s (site %s:%d:%d)", e.Callee, file, e.Line, e.Col)
		if e.Line < 1 || e.Line > len(lines) || e.Col < 1 || e.Col > len(lines[e.Line-1])+1 {
			return nil, fmt.Errorf("%s: the site is outside the fixture", at)
		}
		pre, text := lines[e.Line-1][:e.Col-1], lines[e.Line-1][e.Col-1:]
		if err := rustStdGuard(at, text, stdNames); err != nil {
			return nil, err
		}
		r := Resolved{Edge: e}
		name, named := rustCalleeName(e.Callee)
		sym := e.Via == "" && named && slices.Contains(kinds, "extern-symbol") && rustNoMangleAt(all, e.Callee) && rustCallRe(name).MatchString(text)
		value := e.Via == "" && (rustValueCallee(all, e.Callee) && rustValueCall(all, lines[:e.Line-1], pre, text, rustClosureIDRe.MatchString(e.Callee)) || rustClosureIIFE(file, pre, text, e))
		if sym || e.Via != "" || !value && (!named || !(rustCallRe(name).MatchString(text) || rustFnPointerCall(lines[:e.Line-1], text, name) || rustMacroFnCall(macros, all, e, text) || rustMacroParamCall(macros, file, e, text) || rustUseAliasCall(lines[:e.Line-1], text, name))) {
			r.Implicit = true
			var ks []string
			deriveWrites := rustDeriveWritesField(ownDerives, pre, text, e) // the one decision: this site is a `fmt` that a derive's `write!` makes
			for _, k := range kinds {
				if rustConstructs[k](pre, text, e) || k == "extern-symbol" && sym || k == "proc-macro-derive" && deriveWrites {
					ks = append(ks, k)
				}
			}
			if len(ks) != 1 {
				return nil, fmt.Errorf("%s: an observed implicit call that %d of the implicit_calls kinds %v claim, need exactly one", at, len(ks), kinds)
			}
			r.Kind = ks[0]
			if strings.HasPrefix(r.Kind, "for-") { // the cause is the loop: its `for` keyword, which the header regexp found in front of the site
				r.Stmt, r.StmtCol = e.Line, strings.LastIndex(pre[:strings.LastIndex(pre, " in ")], "for")+1
			}
			if r.Kind == "extern-symbol" { // the cause is the call, which is the site
				r.Stmt, r.StmtCol = e.Line, e.Col
			}
			if r.Kind == "asm-call" { // the cause is the asm block, which is the site; the call is in its template, and the `sym` operand names the callee
				if !rustAsmSym(lines, e.Line-1, name) {
					return nil, fmt.Errorf("%s: no `sym %s` operand in the asm! block at the site", at, name)
				}
				r.Stmt, r.StmtCol = e.Line, e.Col
			}
			if r.Kind == "try-from" { // the cause is the `?` that ends the operand starting at the site
				if strings.Count(rustTryStmtRe.FindString(text), "?") > 1 {
					return nil, fmt.Errorf("%s: a nested `?` in the operand is not supported: the take would give the inner `?` as stmt", at)
				}
				r.Stmt, r.StmtCol = e.Line, e.Col+len(rustTryRe.FindString(text))-1
			}
			if o, ok := rustOpKinds[r.Kind]; ok { // the cause is the operator that follows the left operand at the site
				r.Stmt, r.StmtCol, r.ViaSyntax = e.Line, e.Col+o.re.FindStringSubmatchIndex(text)[2], o.syntax
			}
			switch r.Kind {
			case "fmt", "clone", "macro-eq", "macro-expansion", "proc-macro-derive": // the cause is the macro invocation, which is the site; std documents the macro by its path
				r.Stmt, r.StmtCol = e.Line, e.Col
				if e.Via == "std" {
					r.ViaEntry = "std::" + rustMacro(text)
					if r.Kind == "proc-macro-derive" && deriveWrites { // the `write!` that the derive's output writes; the site is the derive's name
						r.ViaEntry = "std::write"
					}
				}
			}
			switch r.Kind { // the cause is the spawn, which is the site; the entry is the std function the wrapper stands for
			case "thread-spawn":
				r.Stmt, r.StmtCol, r.ViaEntry = e.Line, e.Col, "std::thread::spawn"
			case "thread-scope":
				r.Stmt, r.StmtCol, r.ViaEntry = e.Line, e.Col, "std::thread::scope"
			}
			if r.Kind == "derive" { // the cause is the trait in the derive attribute above the type
				tr := rustDeriveTraits[name]
				if e.Via == "std" {
					r.Stmt, r.StmtCol, r.ViaSyntax = e.Line, e.Col, "derive"
				} else if l, c, ok := rustDeriveStmt(lines, e.Line, tr); ok {
					r.Stmt, r.StmtCol = l, c
				} else {
					return nil, fmt.Errorf("%s: no #[derive(%s)] above the type of the field at the site", at, tr)
				}
			}
			if r.Kind == "std-callback" { // the source calls the std function at the site: via_entry, no via_syntax
				r.ViaEntry, _ = rustStdEntry(text)
			}
			if r.Kind == "alloc" || r.Kind == "dealloc" { // the cause is the call of std at the site (`Box::new(..)`, `drop(..)`), which std documents by its path
				r.Stmt, r.StmtCol = e.Line, e.Col
				r.ViaEntry = "std::boxed::Box::new"
				if r.Kind == "dealloc" {
					r.ViaEntry = rustDropEntry(string(src), rustSiteOffset(lines, e.Line, e.Col), text)
				}
			}
			if r.Kind == "drop" { // the cause is the end of the scope or statement, which is the site
				r.Stmt, r.StmtCol = e.Line, e.Col
				if e.Via == "std" {
					r.ViaEntry = rustDropEntry(string(src), rustSiteOffset(lines, e.Line, e.Col), text)
				}
			}
			switch r.Kind {
			case "for-iter-callback":
				r.ViaSyntax = "for-iteration"
			case "try-from":
				r.ViaSyntax = "try-operator"
			}
			used[r.Kind] = true
		}
		out = append(out, r)
	}
	var missing []string
	for _, k := range kinds {
		if !used[k] {
			missing = append(missing, k)
		}
	}
	if sort.Strings(missing); len(missing) > 0 {
		return out, &NotObservedError{Kinds: missing}
	}
	return out, nil
}

var rustNoMangleRe = regexp.MustCompile(`^\s*#\[(?:unsafe\()?no_mangle\)?\]`)

// rustNoMangleAt says whether the definition that the callee id "fixture.rs:L:C name" names has a `#[no_mangle]` attribute
// (`#[unsafe(no_mangle)]` in edition 2024) in the lines above it, before the previous item: a call of it written through an
// `extern` declaration is resolved by the linker, by symbol, and is the kind `extern-symbol` (§3).
func rustNoMangleAt(files map[string][]string, callee string) bool {
	m := calleeAtRe.FindStringSubmatch(callee)
	if m == nil {
		return false
	}
	lines := files[m[1]]
	l, err := strconv.Atoi(m[2])
	if err != nil || l < 1 || l > len(lines) {
		return false
	}
	for i := l - 2; i >= 0 && i >= l-5; i-- {
		if rustNoMangleRe.MatchString(lines[i]) {
			return true
		}
		if !strings.HasPrefix(strings.TrimSpace(lines[i]), "#[") && !strings.HasPrefix(strings.TrimSpace(lines[i]), "pub extern") && !strings.HasPrefix(strings.TrimSpace(lines[i]), "extern") {
			return false
		}
	}
	return false
}

// rustStdGuard fails when the call at a site is a name of rustStdEntries that the input hash does not cover (names: rustStdNamesIn of the
// fixture's source). The hash includes an entry only by the name written in the source; a site that the resolver reads as that name
// but the hash does not see would let -skip-unchanged keep a stale truth, so it fails here instead.
func rustStdGuard(at, text string, names []string) error {
	if m := rustStdCallbackRe.FindStringSubmatch(text); m != nil {
		if _, ok := rustStdEntries[m[1]]; ok && !slices.Contains(names, m[1]) {
			return fmt.Errorf("%s: input not in hash: the std entry %q is read at the site, and the input hash of the fixture does not include it (rustStdNamesIn, harness/truth/inputs.go)", at, m[1])
		}
	}
	return nil
}

// The macro model. A fixture may define an item through one shared single-arm `macro_rules!` whose transcriber holds a probe, and invoke it for
// each type: `def_thru!(thru_int, i64);`. The probe sits once, at the `fn $f` of the transcriber, so its callee id names the transcriber and
// not the function the call at a site names (`thru_int(a)`). The model binds each invocation's metavariables (of the kinds `ident` and `ty`
// only) and pairs the two: a probe at `fn $f` is the callee of a call of any name that an invocation binds to `$f`. A macro with more than one
// arm, a repetition, or another fragment kind is not modeled: its calls are read as before (a call that no rule claims still fails the take).
// The model is read from the source text only (no expansion), and cached per file set.

// rustMacroDef is a modeled macro: the lines of its transcriber (1-based, inclusive) and the arguments of each invocation, by metavariable.
type rustMacroDef struct {
	file     string
	from, to int
	// repeat is set when the last matcher is a repetition `$($n:frag),*`: the invocation may then have more arguments than the plain
	// parameters, down to repMin more. The repeated bindings are not read; only the plain parameters are bound.
	repeat bool
	repMin int
	// repMax is the most arguments beyond the plain parameters that the repetition takes: 1 for `?`, unbounded (-1) for `*` and `+`.
	repMax int
	invs   []map[string]string
}

// bound is the names that the invocations bind to the metavariable param.
func (d *rustMacroDef) bound(param string) []string {
	var out []string
	for _, b := range d.invs {
		if v, ok := b[param]; ok {
			out = append(out, v)
		}
	}
	return out
}

type rustMacroModel []*rustMacroDef

// at is the modeled macro whose transcriber holds line of file, or nil.
func (m rustMacroModel) at(file string, line int) *rustMacroDef {
	for _, d := range m {
		if d.file == file && d.from <= line && line <= d.to {
			return d
		}
	}
	return nil
}

var (
	rustMacroRulesRe = regexp.MustCompile(`\bmacro_rules!\s*(\w+)\s*\{`)
	rustMacroArmRe   = regexp.MustCompile(`^\s*\(((?:[^()]|\([^()]*\))*)\)\s*=>\s*\{`) // the matcher may hold one level of parentheses: `$($n:lit),*`
	// rustMacroRepRe is a repetition `$($n:frag)`, with the quantifier (`*`, `+`, `?`) that follows it, if it is not a piece of its own after the separator.
	rustMacroRepRe   = regexp.MustCompile(`^\$\(\s*\$\w+\s*:\s*\w+\s*\)\s*([*+?])?$`)
	rustMacroQuantRe = regexp.MustCompile(`^[*+?]$`)
	rustMacroParamRe = regexp.MustCompile(`^\$(\w+)\s*:\s*(ident|ty)$`)
	rustIdentRe      = regexp.MustCompile(`^\w+$`)
	rustMacroModels  sync.Map // file-set key -> rustMacroModel
)

// rustMatchClose is the index of the bracket that closes the one at s[open], skipping strings, char literals, and `//` and (nested) `/* */`
// comments; -1 if there is none. A `'` that opens no char literal is a lifetime and is skipped alone.
func rustMatchClose(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '"':
			for i++; i < len(s) && s[i] != '"'; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		case '\'':
			if i+1 < len(s) && s[i+1] == '\\' { // '\n', '\'', '\u{..}'
				for i += 3; i < len(s) && s[i] != '\''; i++ { // i+2 is the escaped char, which may be a quote
				}
			} else if i+2 < len(s) && s[i+2] == '\'' { // 'x', '"', '{'
				i += 2
			} else if r, n := utf8.DecodeRuneInString(s[i+1:]); n > 1 && i+1+n < len(s) && s[i+1+n] == '\'' && r != utf8.RuneError { // a char of more than one byte
				i += 1 + n
			}
		case '/':
			if i+1 < len(s) && s[i+1] == '/' {
				for i < len(s) && s[i] != '\n' {
					i++
				}
			} else if i+1 < len(s) && s[i+1] == '*' {
				for n := 0; i < len(s); i++ {
					if strings.HasPrefix(s[i:], "/*") {
						n++
						i++
					} else if strings.HasPrefix(s[i:], "*/") {
						i++
						if n--; n == 0 {
							break
						}
					}
				}
			}
		case '(', '{', '[':
			depth++
		case ')', '}', ']':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

// rustSplitArgs splits the arguments of an invocation at the commas outside brackets and the `<..>` of a type; the `>` of `->` is not a bracket.
func rustSplitArgs(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{', '<':
			depth++
		case ')', ']', '}':
			depth--
		case '>':
			if i == 0 || s[i-1] != '-' { // the `>` of `->` (`fn(i64) -> i64`) closes nothing
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	return append(parts, strings.TrimSpace(s[start:]))
}

// rustMacros reads the model of the files srcs; it is cached by the contents of the set.
func rustMacros(srcs map[string][]byte) rustMacroModel {
	h := sha256.New()
	for _, f := range slices.Sorted(maps.Keys(srcs)) {
		fmt.Fprintf(h, "%d:%s%d:", len(f), f, len(srcs[f]))
		h.Write(srcs[f])
	}
	key := string(h.Sum(nil))
	if m, ok := rustMacroModels.Load(key); ok {
		return m.(rustMacroModel)
	}
	m := rustReadMacros(srcs)
	rustMacroModels.Store(key, m)
	return m
}

func rustReadMacros(srcs map[string][]byte) rustMacroModel {
	var model rustMacroModel
	params := map[*rustMacroDef][]string{}
	names := map[*rustMacroDef]string{}
	lineOf := func(s string, i int) int { return 1 + strings.Count(s[:i], "\n") }
	files := slices.Sorted(maps.Keys(srcs))
	for _, f := range files {
		s := string(srcs[f])
		for _, m := range rustMacroRulesRe.FindAllStringSubmatchIndex(s, -1) {
			open := m[1] - 1
			end := rustMatchClose(s, open)
			if end < 0 {
				continue
			}
			body := s[open+1 : end]
			arm := rustMacroArmRe.FindStringSubmatchIndex(body)
			if arm == nil {
				continue
			}
			tOpen := arm[1] - 1
			tEnd := rustMatchClose(body, tOpen)
			if tEnd < 0 || strings.Trim(body[tEnd+1:], " \t\r\n;") != "" { // more than one arm
				continue
			}
			var ps []string
			ok, repeat, repMin, repMax := true, false, 0, 0
			pieces := rustSplitArgs(body[arm[2]:arm[3]])
			for i := 0; i < len(pieces) && ok; i++ {
				if rm := rustMacroRepRe.FindStringSubmatch(pieces[i]); rm != nil { // a repetition: only as the last matcher
					q := rm[1]
					if q == "" && i+1 < len(pieces) && rustMacroQuantRe.MatchString(pieces[i+1]) { // `$($n:lit),*`: the separator split the quantifier off
						q = pieces[i+1]
						i++
					}
					ok = q != "" && i == len(pieces)-1
					repeat = true
					if q == "+" {
						repMin = 1
					}
					if q != "?" {
						repMax = -1
					} else {
						repMax = 1
					}
					continue
				}
				pm := rustMacroParamRe.FindStringSubmatch(pieces[i])
				if pm == nil {
					ok = false
					break
				}
				ps = append(ps, pm[1])
			}
			if !ok {
				continue
			}
			d := &rustMacroDef{file: f, from: lineOf(s, open+1+tOpen), to: lineOf(s, open+1+tEnd), repeat: repeat, repMin: repMin, repMax: repMax}
			params[d], names[d] = ps, s[m[2]:m[3]]
			model = append(model, d)
		}
	}
	for _, d := range model {
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(names[d]) + `!\s*\(`)
		for _, f := range files {
			s := string(srcs[f])
			for _, m := range re.FindAllStringIndex(s, -1) {
				end := rustMatchClose(s, m[1]-1)
				if end < 0 || model.at(f, lineOf(s, m[0])) != nil { // an invocation inside a transcriber is not bound
					continue
				}
				args := rustSplitArgs(s[m[1]:end])
				if n := len(params[d]); len(args) < n+d.repMin || len(args) > n && !d.repeat || d.repMax > 0 && len(args) > n+d.repMax {
					continue
				}
				b := map[string]string{}
				for i, p := range params[d] {
					b[p] = args[i]
				}
				d.invs = append(d.invs, b)
			}
		}
	}
	return model
}

var (
	rustCalleeIDRe = regexp.MustCompile(`^(.+?):(\d+):(\d+) `)
	rustFnParamRe  = regexp.MustCompile(`^fn\s+\$(\w+)`)
)

// rustMacroFnCall tells whether the callee of e is the probe at the `fn $f` of a shared transcriber and the call at the site (text) is of a name that an
// invocation of that macro binds to `$f`. Only an `ident` binding names a function.
func rustMacroFnCall(m rustMacroModel, files map[string][]string, e Edge, text string) bool {
	id := rustCalleeIDRe.FindStringSubmatch(e.Callee)
	if id == nil {
		return false
	}
	line, _ := strconv.Atoi(id[2])
	col, _ := strconv.Atoi(id[3])
	d := m.at(id[1], line)
	ls := files[id[1]]
	if d == nil || line < 1 || line > len(ls) || col < 1 || col > len(ls[line-1]) {
		return false
	}
	fp := rustFnParamRe.FindStringSubmatch(ls[line-1][col-1:])
	if fp == nil {
		return false
	}
	for _, n := range d.bound(fp[1]) {
		if rustIdentRe.MatchString(n) && rustCallRe(n).MatchString(text) {
			return true
		}
	}
	return false
}

var rustMetaCallRe = regexp.MustCompile(`^\$(\w+)\s*\(`)

// rustMacroParamCall tells whether the site (text) is `$a(` in a transcriber, a call through a metavariable, and the callee of e is the name that
// an invocation of that macro binds to `$a` (only a single-identifier binding is read, so a `ty` parameter bound to a plain name counts, a path or a
// generic type does not). The bindings of every invocation of the macro are pooled: the name of any use matches, as the transcriber is shared.
func rustMacroParamCall(m rustMacroModel, file string, e Edge, text string) bool {
	mc := rustMetaCallRe.FindStringSubmatch(text)
	d := m.at(file, e.Line)
	if mc == nil || d == nil {
		return false
	}
	name, ok := rustCalleeName(e.Callee)
	if !ok {
		return false
	}
	for _, n := range d.bound(mc[1]) {
		if n == name {
			return true
		}
	}
	return false
}
