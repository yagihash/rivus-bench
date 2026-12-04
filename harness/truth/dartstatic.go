package truth

import (
	"fmt"
	"regexp"
	"strings"
)

// via_entry of a Dart std edge is decided from the source (§2.3), never from the stack:
// the static type of the receiver and the method name, as the fixture writes them
// ("List.sort", "Iterable.toList", "Stream.toList"). Only the forms the templates use are
// understood: a list literal, a variable declared with a type or initialised with an
// understood expression, a call of a fixture function with a declared return type, and
// `.map(...)` / `.toList()` on those. Anything else is an error: the template has to
// be written so that the type can be told (a typed local).

// The fixed names of the syntax constructs that call into the SDK without any API call in
// the source (`via_syntax`, §3).
const (
	syntaxInterpolation = "interpolation"       // string interpolation calls toString
	syntaxSyncStarIter  = "sync-star-iteration" // a for-in drives the body of a sync* generator
)

var (
	methodAtRe = regexp.MustCompile(`^\.?\s*([\w$]+)`)
	identEndRe = regexp.MustCompile(`[\w$]+$`)
)

// staticViaEntry is "Type.method" for the SDK call whose method name starts the site text
// (`.forEach(...)`, `sort(...)`), or, for an `await recv.method(...)` site, that call.
func staticViaEntry(src, text string, off int) (string, error) {
	var recv, name string
	if rest, ok := strings.CutPrefix(text, "await "); ok {
		if i := strings.IndexByte(rest, ';'); i >= 0 {
			rest = rest[:i]
		}
		rest = strings.TrimRight(rest, " \t")
		if !strings.HasSuffix(rest, ")") {
			return "", fmt.Errorf("await site is not a method call: %q", rest)
		}
		open := matchBack(rest, len(rest)-1)
		if open < 0 {
			return "", fmt.Errorf("unbalanced call in %q", rest)
		}
		head := strings.TrimRight(rest[:open], " \t")
		name = identEndRe.FindString(head)
		head = strings.TrimRight(head[:len(head)-len(name)], " \t")
		if name == "" || !strings.HasSuffix(head, ".") {
			return "", fmt.Errorf("await site is not a method call: %q", rest)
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
	t, err := staticType(src, recv, 0)
	if err != nil {
		return "", fmt.Errorf("the static type of the receiver of .%s: %w (write the receiver as a typed local)", name, err)
	}
	return t + "." + name, nil
}

// matchBack is the index of the bracket that matches the closing one at s[i].
func matchBack(s string, i int) int {
	open := map[byte]byte{')': '(', ']': '['}[s[i]]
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
func staticType(src, p string, depth int) (string, error) {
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
			recv, err := staticType(src, strings.TrimSuffix(before, "."), depth+1)
			if err != nil {
				return "", err
			}
			switch {
			case name == "map" && (recv == "List" || recv == "Iterable"):
				return "Iterable", nil
			case name == "map" && recv == "Stream":
				return "Stream", nil
			case name == "toList" && (recv == "List" || recv == "Iterable"):
				return "List", nil
			}
			return "", fmt.Errorf("the type of %s.%s is not known", recv, name)
		}
		re := regexp.MustCompile(`(?m)^[ \t]*([A-Z][\w$]*)(?:<[^()]*>)?\??[ \t]+` + regexp.QuoteMeta(name) + `[ \t]*(?:<[^()]*>)?\(`)
		if m := re.FindStringSubmatch(src); m != nil {
			return m[1], nil
		}
		return "", fmt.Errorf("%s has no declared return type in the fixture", name)
	}
	name := identEndRe.FindString(p)
	if name == "" || (len(p) > len(name) && (p[len(p)-len(name)-1] == '.' || wordChar(p[len(p)-len(name)-1]))) {
		return "", fmt.Errorf("a receiver that is not a plain variable")
	}
	re := regexp.MustCompile(`(?m)^[ \t]*(?:(?:late|final|const)[ \t]+)*(var|[A-Z][\w$]*)(?:<[^;=()]*>)?\??[ \t]+` + regexp.QuoteMeta(name) + `[ \t]*(?:=([^;]*);)?`)
	var found []string
	for _, m := range re.FindAllStringSubmatchIndex(src, -1) {
		if m[0] < len(p) {
			found = []string{src[m[2]:m[3]], ""}
			if m[4] >= 0 {
				found[1] = src[m[4]:m[5]]
			}
		}
	}
	switch {
	case found == nil:
		return "", fmt.Errorf("no declaration of %s before the call", name)
	case found[0] == "var":
		if found[1] == "" {
			return "", fmt.Errorf("%s is declared with var and no initializer", name)
		}
		return staticType(src, found[1], depth+1)
	}
	return found[0], nil
}
