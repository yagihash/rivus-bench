package combos

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

// The return direction (docs/G14-PLAN.md §2): the sink call of a representative body moves to the caller, and the body returns
// the value it passed to the sink. This file is the classifier (forms T, V, X of §2.1) and the rewrite; it reads reps.json and
// the meaning tables and writes nothing.

// Form is how the sink of a body is rewritten.
type Form string

const (
	FormT Form = "T" // the sink is the last statement, at the top level of the body: the line goes, its argument is the result
	FormV Form = "V" // the sink is nested or followed by statements: it becomes an assignment to a result variable
	FormX Form = "X" // the sink is inside a nested item (Rust fn, impl): not rewritten
)

// Rewritten is a body after the rewrite. Decl is the line to put before the body (V: the result variable, "" for T), Ret is
// the result expression ({RET} of a return template).
type Rewritten struct {
	Form Form
	Decl string
	Body []string
	Ret  string
}

var (
	sinkRe     = regexp.MustCompile(`\bsink\(`)
	tailSinkRe = regexp.MustCompile(`^sink\((.*)\);?$`)
	rustItemRe = regexp.MustCompile(`^(pub\s+)?(unsafe\s+)?(fn|impl|trait|mod)\b`)
)

// resultVar is the name of the result variable of form V (Rust: snake case, as ctx_src).
func resultVar(lang string) string {
	if lang == "rust" {
		return "ctx_res"
	}
	return "ctxRes"
}

func resultDecl(lang string) string {
	switch lang {
	case "go":
		return "ctxRes := 0"
	case "dart":
		return "var ctxRes = 0;"
	}
	return "let mut ctx_res: i64 = 0;"
}

func indented(l string) bool { return l != strings.TrimLeft(l, " \t") }

// sinkArg finds the call `sink(...)` in l: the start of the call, the end after its `)` and its argument.
func sinkArg(l string) (start, end int, arg string, ok bool) {
	loc := sinkRe.FindStringIndex(l)
	if loc == nil {
		return 0, 0, "", false
	}
	depth := 0
	for i := loc[1] - 1; i < len(l); i++ {
		switch l[i] {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return loc[0], i + 1, strings.TrimSpace(l[loc[1]:i]), true
			}
		}
	}
	return 0, 0, "", false
}

// RewriteBody classifies the one sink call of the body (the lines of a representative with the slots filled) and rewrites it.
// A body of form X is returned as it is.
func RewriteBody(lang string, body []string) (Rewritten, error) {
	idx := -1
	for i, l := range body {
		if sinkRe.MatchString(l) {
			if idx >= 0 {
				return Rewritten{}, fmt.Errorf("two sink calls in the body")
			}
			idx = i
		}
	}
	if idx < 0 {
		return Rewritten{}, fmt.Errorf("no sink call in the body")
	}
	l := body[idx]
	if indented(l) {
		for i := idx - 1; i >= 0; i-- {
			if strings.TrimSpace(body[i]) != "" && !indented(body[i]) {
				if lang == "rust" && rustItemRe.MatchString(body[i]) {
					return Rewritten{Form: FormX, Body: body}, nil
				}
				break
			}
		}
	}
	last := len(body) - 1
	for last >= 0 && strings.TrimSpace(body[last]) == "" {
		last--
	}
	if m := tailSinkRe.FindStringSubmatch(l); m != nil && idx == last {
		if _, _, arg, ok := sinkArg(l); ok && arg == strings.TrimSpace(m[1]) {
			return Rewritten{Form: FormT, Body: append([]string{}, body[:idx]...), Ret: arg}, nil
		}
	}
	s, e, arg, ok := sinkArg(l)
	if !ok {
		return Rewritten{}, fmt.Errorf("the sink call is not closed on its line")
	}
	v := resultVar(lang)
	out := append([]string{}, body...)
	out[idx] = l[:s] + v + " = " + arg + l[e:]
	return Rewritten{Form: FormV, Decl: resultDecl(lang), Body: out, Ret: v}, nil
}

// fillFor fills a body of the row for the language, with the source slot `from` as the parameter.
func fillFor(lang string, m table.Meaning, from string) []string {
	var out []string
	for _, l := range m.Body {
		switch lang {
		case "go":
			l = bodyFill(m, l, "fn", from, ParamName, table.TypeInt, table.TypeInt)
		case "dart":
			l = dartFill(m, l, "fn", from, table.TypeInt, table.TypeInt)
		default:
			l = rustFill(m, l, "fn", from, RustParam, table.TypeInt, table.TypeInt)
		}
		out = append(out, l)
	}
	return out
}

// ReturnForms is the form of the body of every fixture that has G13 combos (a fixture all of whose cells are n/a in
// templates/<lang>/combos/na.json has none and is left out), by fixture id.
func ReturnForms(root, lang string) (map[string]Form, error) {
	reps, err := Read(root, lang)
	if err != nil {
		return nil, err
	}
	na, err := readReasons(root, lang, "na")
	if err != nil {
		return nil, err
	}
	ms, err := table.LoadMeaningDir(filepath.Join(root, "templates", lang, "meaning"))
	if err != nil {
		return nil, err
	}
	meaning := map[string]table.Meaning{}
	for _, m := range ms {
		kind, variant, _ := strings.Cut(m.Row, "#")
		if variant == "" {
			variant = "-"
		}
		meaning[gen.ID(table.Row{Kind: kind, Variant: variant})] = m
	}
	out := map[string]Form{}
	for id, rep := range reps {
		m, ok := meaning[id]
		if !ok {
			return nil, fmt.Errorf("%s: entry %s has no meaning table", lang, id)
		}
		if na[id+"@call"] != "" {
			continue
		}
		from := ""
		for _, fid := range []string{rep.E, rep.I} {
			for _, f := range m.Flows {
				if f.ID == fid && fid != "" && from == "" {
					from = f.From
				}
			}
		}
		if from == "" {
			from = m.Control
		}
		rw, err := RewriteBody(lang, fillFor(lang, m, from))
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", lang, id, err)
		}
		out[id] = rw.Form
	}
	return out, nil
}

// CheckReturn enforces G14-PLAN §2.1: every representative is T or V, or is n/a in templates/<lang>/combos/ret/na.json (a key
// is a fixture id); an entry for a fixture that is not X, or for no fixture, is a problem too.
func CheckReturn(root, lang string) []string {
	forms, err := ReturnForms(root, lang)
	if err != nil {
		return []string{err.Error()}
	}
	na, err := readReasons(root, lang, filepath.Join("ret", "na"))
	if err != nil {
		return []string{err.Error()}
	}
	var errs []string
	for id, f := range forms {
		_, has := na[id]
		if f == FormX && !has {
			errs = append(errs, fmt.Sprintf("%s: %s: the sink is in a nested item (form X) and has no entry in templates/%s/combos/ret/na.json", lang, id, lang))
		} else if f != FormX && has {
			errs = append(errs, fmt.Sprintf("%s: %s: n/a in ret/na.json but its form is %s", lang, id, f))
		}
	}
	for id := range na {
		if _, ok := forms[id]; !ok {
			errs = append(errs, fmt.Sprintf("%s: ret/na.json: %s is not a fixture with combos", lang, id))
		}
	}
	sort.Strings(errs)
	return errs
}

// GenerateReturn is gen-combos -dir ret: it checks the forms, then writes combos/<lang>/return from the templates under
// templates/<lang>/combos/ret. There is no such template yet (G14-CORE), so it writes nothing.
func GenerateReturn(root, lang string) error {
	if errs := CheckReturn(root, lang); len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return nil
}
