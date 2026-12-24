package truth

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// via_entry of a Dart std edge is decided from the source (§2.3), never from the stack:
// the static type of the receiver and the method name, as the fixture writes them
// ("List.sort", "Iterable.toList", "Stream.toList"). Only the forms the templates use are
// understood: a list literal, a variable declared with a type or initialised with an
// understood expression, a call of a fixture function with a declared return type, a named
// constructor or static method of an SDK class that returns the class (dartStatics), and
// `.map(...)` / `.toList()` on those. At an `await` site the awaited text, up to the `;`, is one
// postfix expression, and its last member may also be a getter of Stream (streamGetters).
// Anything else is an error: the template has to be written so that the type can be told (a
// typed local).

// The fixed names of the syntax constructs that call into the SDK without any API call in
// the source (`via_syntax`, §3).
const (
	syntaxInterpolation = "interpolation"       // string interpolation calls toString
	syntaxSyncStarIter  = "sync-star-iteration" // a for-in drives the body of a sync* generator
)

var (
	methodAtRe = regexp.MustCompile(`^\.?\s*([\w$]+)`)
	topLineRe  = regexp.MustCompile(`(?m)^[^\s}/]`)
	identEndRe = regexp.MustCompile(`[\w$]+$`)
	// the class Function written before `.apply` (G22 D4): not a variable or a member called Function
	functionRecvRe = regexp.MustCompile(`(?:^|[^\w$.])Function$`)
)

// dartStatics are, per SDK class, the named constructors and the static methods whose declared return type is the class
// (`static Future<List<T>> wait` of Future; not `static void copyRange` of List), as the SDK's source declares them.
var dartStatics = map[string][]string{
	"Future":   {"any", "delayed", "doWhile", "error", "forEach", "microtask", "pause", "sync", "syncValue", "value", "wait"},
	"Iterable": {"castFrom", "empty", "generate", "withIterator"},
	"List":     {"castFrom", "empty", "filled", "from", "generate", "of", "unmodifiable", "unmodifiableOf"},
	"Map":      {"castFrom", "from", "fromEntries", "fromIterable", "fromIterables", "identity", "of", "unmodifiable", "unmodifiableOf"},
	"Set":      {"castFrom", "from", "identity", "of", "unmodifiable"},
	"Stream":   {"castFrom", "empty", "error", "eventTransformed", "fromFuture", "fromFutures", "fromIterable", "multi", "periodic", "value"},
}

// streamGetters are the getters of Stream that listen to it and return a Future. The getters of Iterable are synchronous: an
// `await` of one waits for the element, which something else runs, so they are not here.
var streamGetters = []string{"first", "isEmpty", "last", "length", "single"}

// postfixRe matches a postfix expression whose bracket groups are collapsed (\x01 for parentheses, \x02 for square brackets):
// names, `.`, `?.`, `!`, calls, indexes and type arguments, and no operator.
var postfixRe = regexp.MustCompile(`^(?:(?:const|new)\s+)?(?:[\w$]+|\x01|\x02)(?:\s*\??\.\s*[\w$]+|\s*\x01|\??\x02|!|<[\w$\s,.?<>\x01]*>(?:\x01|\.[\w$]+))*$`)

var (
	parensRe   = regexp.MustCompile(`\([^()]*\)`)
	bracketsRe = regexp.MustCompile(`\[[^\[\]]*\]`)
)

// isPostfix tells whether s is one postfix expression, so that its last member is what an `await` before it waits for.
func isPostfix(s string) bool {
	for {
		next := bracketsRe.ReplaceAllString(parensRe.ReplaceAllString(s, "\x01"), "\x02")
		if next == s {
			return postfixRe.MatchString(s)
		}
		s = next
	}
}

// staticViaEntry is "Type.method" for the SDK call whose method name starts the site text
// (`.forEach(...)`, `sort(...)`), or, for an `await recv.method(...)` or `await recv.getter` site, that call or getter.
func staticViaEntry(src, text string, off int) (string, error) {
	var recv, name string
	var getter bool
	if strings.HasPrefix(text, "await ") {
		rest := src[off+len("await "):] // not only the line of the site: the expression may go on
		if i := strings.IndexByte(rest, ';'); i >= 0 {
			rest = rest[:i]
		}
		rest = strings.TrimRight(rest, " \t\r\n")
		if !isPostfix(rest) {
			return "", fmt.Errorf("await site is not one method call or getter: %q", rest)
		}
		head := rest
		if getter = !strings.HasSuffix(rest, ")"); !getter {
			open := matchBack(rest, len(rest)-1)
			if open < 0 {
				return "", fmt.Errorf("unbalanced call in %q", rest)
			}
			head = strings.TrimRight(rest[:open], " \t\r\n")
		}
		name = identEndRe.FindString(head)
		head = strings.TrimRight(head[:len(head)-len(name)], " \t\r\n")
		if name == "" || !strings.HasSuffix(head, ".") {
			return "", fmt.Errorf("await site is not a method call or a getter: %q", rest)
		}
		recv = src[:off+len("await ")+len(head)-1]
	} else {
		m := methodAtRe.FindStringSubmatch(text)
		if m == nil {
			return "", fmt.Errorf("no method name at %q", text)
		}
		name = m[1]
		recv = strings.TrimRight(src[:off], " \t\n")
		if !strings.HasPrefix(text, ".") {
			recv = strings.TrimSuffix(strings.TrimSuffix(recv, "."), "?")
		}
	}
	if name == "apply" && (functionRecvRe.MatchString(recv) || prefixedFunction(src, recv)) { // Function.apply(f, args): a static call, the receiver is the class
		return "Function.apply", nil
	}
	t, err := staticType(src, recv, len(recv), 0)
	if err != nil {
		return "", fmt.Errorf("the static type of the receiver of .%s: %w (write the receiver as a typed local)", name, err)
	}
	if getter && (t != "Stream" || !slices.Contains(streamGetters, name)) {
		return "", fmt.Errorf("%s.%s is not a known getter of Stream", t, name)
	}
	return t + "." + name, nil
}

// sdkClass is the class of dartStatics that the text p ends with, written bare or with type arguments (`Map<String, List<int>>`),
// or "" when p ends with something else, or the file declares that name itself.
func sdkClass(src, p string) string {
	p = strings.TrimRight(p, " \t\n")
	if strings.HasSuffix(p, ">") {
		lt := matchBack(p, len(p)-1)
		if lt < 0 {
			return ""
		}
		p = strings.TrimRight(p[:lt], " \t\n")
	}
	name := identEndRe.FindString(p)
	if dartStatics[name] == nil || strings.HasSuffix(strings.TrimRight(p[:len(p)-len(name)], " \t\n"), ".") {
		return ""
	}
	if regexp.MustCompile(`\b(?:class|mixin|enum|typedef|extension[ \t]+type(?:[ \t]+const)?)[ \t]+` + name + `\b`).MatchString(src) {
		return ""
	}
	return name
}

// prefixedFunction tells whether the text before the site (recv) ends with `prefix.Function` for an import prefix of the file
// (`import 'dart:core' as core;`); only a prefix of `dart:core` counts.
func prefixedFunction(src, recv string) bool {
	m := prefixedFunctionRe.FindStringSubmatch(recv)
	if m == nil {
		return false
	}
	re, ok := prefixImportRes.Load(m[1])
	if !ok {
		re, _ = prefixImportRes.LoadOrStore(m[1], regexp.MustCompile(`(?m)^\s*import\s+['"]dart:core['"]\s+as\s+`+regexp.QuoteMeta(m[1])+`\s*(?:show|hide|;)`))
	}
	return re.(*regexp.Regexp).MatchString(src)
}

// prefixImportRes caches, per prefix, the regexp of its `import 'dart:core' as <prefix>`.
var prefixImportRes sync.Map

var prefixedFunctionRe = regexp.MustCompile(`(?:^|[^\w$.])([\w$]+)\.Function$`)

// matchBack is the index of the bracket that matches the closing one at s[i].
func matchBack(s string, i int) int {
	open := map[byte]byte{')': '(', ']': '[', '>': '<'}[s[i]]
	d := 0
	for j := i; j >= 0; j-- {
		switch s[j] {
		case s[i]:
			d++
		case open:
			if d--; d == 0 {
				return j
			}
		}
	}
	return -1
}

// staticType is the (generic-free) static type of the expression that ends the text p.
func staticType(src, p string, pos, depth int) (string, error) {
	if depth > 8 {
		return "", fmt.Errorf("expression too deep")
	}
	p = strings.TrimRight(p, " \t\n")
	switch {
	case strings.HasSuffix(p, "]"):
		open := matchBack(p, len(p)-1)
		if open > 0 && (wordChar(p[open-1]) || p[open-1] == ')' || p[open-1] == ']') {
			return "", fmt.Errorf("an index expression is not a list literal")
		}
		if open < 0 {
			return "", fmt.Errorf("unbalanced brackets")
		}
		return "List", nil
	case strings.HasSuffix(p, ")"):
		open := matchBack(p, len(p)-1)
		if open < 0 {
			return "", fmt.Errorf("unbalanced parentheses")
		}
		head := strings.TrimRight(p[:open], " \t\n")
		if strings.HasSuffix(head, ">") { // explicit type arguments
			lt := strings.LastIndexByte(head, '<')
			if lt < 0 {
				return "", fmt.Errorf("unbalanced type arguments")
			}
			head = strings.TrimRight(head[:lt], " \t\n")
		}
		name := identEndRe.FindString(head)
		if name == "" {
			return "", fmt.Errorf("a call of something other than a named function")
		}
		before := strings.TrimRight(head[:len(head)-len(name)], " \t\n")
		if strings.HasSuffix(before, ".") {
			target := strings.TrimSuffix(before, ".")
			if class := sdkClass(src, target); class != "" { // `Stream.fromIterable(..)`: the class, not a variable
				if !slices.Contains(dartStatics[class], name) {
					return "", fmt.Errorf("the type of %s.%s is not known", class, name)
				}
				return class, nil
			}
			recv, err := staticType(src, target, pos, depth+1)
			if err != nil {
				return "", err
			}
			switch {
			case (name == "map" || name == "where") && (recv == "List" || recv == "Iterable"):
				return "Iterable", nil
			case name == "map" && recv == "Stream":
				return "Stream", nil
			case name == "toList" && (recv == "List" || recv == "Iterable"):
				return "List", nil
			}
			return "", fmt.Errorf("the type of %s.%s is not known", recv, name)
		}
		// Top-level declarations only (no indentation): a method of the same name is not it.
		re := regexp.MustCompile(`(?m)^([A-Z][\w$]*)(?:<[^()]*>)?\??[ \t]+` + regexp.QuoteMeta(name) + `[ \t]*(?:<[^()]*>)?\(`)
		var types []string
		for _, m := range re.FindAllStringSubmatch(src, -1) {
			if !slices.Contains(types, m[1]) {
				types = append(types, m[1])
			}
		}
		switch len(types) {
		case 1:
			return types[0], nil
		case 0:
		default:
			return "", fmt.Errorf("%s is declared at top level with different return types %v", name, types)
		}
		return "", fmt.Errorf("%s has no declared return type in the fixture", name)
	}
	name := identEndRe.FindString(p)
	if name == "" || (len(p) > len(name) && (p[len(p)-len(name)-1] == '.' || wordChar(p[len(p)-len(name)-1]))) {
		return "", fmt.Errorf("a receiver that is not a plain variable")
	}
	// Only the enclosing top-level declaration (a function or a class) is searched, then the
	// top level; a name declared there with different types is an error, not a guess.
	unit := 0
	for _, m := range topLineRe.FindAllStringIndex(src[:pos], -1) {
		unit = m[0]
	}
	decl := func(indent, from, to string, base int) (string, error) {
		re := regexp.MustCompile(`(?m)^` + indent + `(?:(?:late|final|const)[ \t]+)*(var|final|const|[A-Z][\w$]*)(?:<[^;=()]*>)?\??[ \t]+` + regexp.QuoteMeta(name) + `[ \t]*(?:=([^;]*);|;)`)
		var types []string
		for _, m := range re.FindAllStringSubmatchIndex(from, -1) {
			if m[0] >= len(to) {
				continue
			}
			t := from[m[2]:m[3]]
			if t == "var" || t == "final" || t == "const" { // no type: it is the initializer's
				if m[4] < 0 {
					return "", fmt.Errorf("%s is declared without a type and no initializer", name)
				}
				var err error
				if t, err = staticType(src, from[m[4]:m[5]], base+m[0], depth+1); err != nil {
					return "", err
				}
			}
			if !slices.Contains(types, t) {
				types = append(types, t)
			}
		}
		switch len(types) {
		case 0:
			return "", nil
		case 1:
			return types[0], nil
		}
		return "", fmt.Errorf("%s is declared with different types %v", name, types)
	}
	t, err := decl(`[ \t]*`, src[unit:], src[unit:pos], unit)
	if err != nil || t != "" {
		return t, err
	}
	t, err = decl(``, src, src[:pos], 0)
	if err != nil || t != "" {
		return t, err
	}
	return "", fmt.Errorf("no declaration of %s before the call", name)
}
