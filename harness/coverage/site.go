package coverage

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Badge is a shields.io endpoint JSON (https://shields.io/badges/endpoint-badge).
type Badge struct {
	SchemaVersion int    `json:"schemaVersion"`
	Label         string `json:"label"`
	Message       string `json:"message"`
	Color         string `json:"color"`
}

// Color thresholds: the share of the countable rows (all but n/a) that have a template.
// All done is brightgreen; otherwise >= 75% green, >= 50% yellow, >= 25% orange, else red.
func color(c Counts) string {
	n := c.countable()
	switch {
	case n <= 0:
		return "lightgrey"
	case c.Template+c.Nondeterministic == n:
		return "brightgreen"
	case (c.Template+c.Nondeterministic)*4 >= n*3:
		return "green"
	case (c.Template+c.Nondeterministic)*2 >= n:
		return "yellow"
	case (c.Template+c.Nondeterministic)*4 >= n:
		return "orange"
	}
	return "red"
}

// Badges returns the badges by file name (without .json): "<lang>" for the grammar rows of a language,
// "<lang>-<category>" for each syntax category of it, and "<lang>-traps" when it has trap rows.
func Badges(sum Summary) map[string]Badge {
	out := map[string]Badge{}
	for _, c := range sum.Categories {
		out[c.ID] = badge("all", c.Grammar)
		for _, g := range c.Groups {
			out[c.ID+"-"+g.ID] = badge(g.ID, g.Counts)
		}
		if c.Trap.Total > 0 {
			out[c.ID+"-traps"] = badge("traps", c.Trap)
		}
	}
	return out
}

// msg is "done/total": rows with a template (deterministic or not) over the countable rows.
// The full breakdown (nondeterministic, todo) stays on the coverage page.
func msg(c Counts) string {
	return fmt.Sprintf("%d/%d", c.Template+c.Nondeterministic, c.countable())
}

func badge(label string, c Counts) Badge {
	return Badge{1, label, msg(c), color(c)}
}

var codeSpan = regexp.MustCompile("`([^`]*)`")

func inline(s string) string {
	return codeSpan.ReplaceAllString(html.EscapeString(s), "<code>$1</code>")
}

func cells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	var parts []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '\\' && i+1 < len(line) && line[i+1] == '|':
			cur.WriteByte('|')
			i++
		case line[i] == '|':
			parts = append(parts, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(line[i])
		}
	}
	return append(parts, strings.TrimSpace(cur.String()))
}

// HTML renders COVERAGE.md (headings, paragraphs, code spans and pipe tables only) as one static page.
func HTML(md []byte) []byte {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\"><title>rivus-bench coverage</title>\n")
	b.WriteString("<style>body{font:14px/1.5 sans-serif;margin:2em}table{border-collapse:collapse}td,th{border:1px solid #ccc;padding:2px 6px;text-align:left}code{background:#f4f4f4}</style>\n</head><body>\n")
	inTable := false
	var para []string // consecutive non-blank lines of one paragraph
	flush := func() {
		if len(para) > 0 {
			b.WriteString("<p>" + inline(strings.Join(para, " ")) + "</p>\n")
			para = nil
		}
	}
	closeTable := func() {
		flush()
		if inTable {
			b.WriteString("</tbody></table>\n")
			inTable = false
		}
	}
	for _, line := range strings.Split(string(md), "\n") {
		switch {
		case strings.HasPrefix(line, "|"):
			flush()
			if strings.HasPrefix(line, "|---") {
				continue
			}
			tag, row := "td", cells(line)
			if !inTable {
				b.WriteString("<table><thead>")
				tag, inTable = "th", true
			}
			b.WriteString("<tr>")
			for _, c := range row {
				b.WriteString("<" + tag + ">" + inline(c) + "</" + tag + ">")
			}
			b.WriteString("</tr>")
			if tag == "th" {
				b.WriteString("</thead><tbody>")
			}
			b.WriteString("\n")
			continue
		case strings.HasPrefix(line, "## "):
			closeTable()
			b.WriteString("<h2>" + inline(line[3:]) + "</h2>\n")
		case strings.HasPrefix(line, "# "):
			closeTable()
			b.WriteString("<h1>" + inline(line[2:]) + "</h1>\n")
		case strings.TrimSpace(line) != "":
			if inTable {
				closeTable()
			}
			para = append(para, strings.TrimSpace(line))
		default:
			closeTable()
		}
	}
	closeTable()
	b.WriteString("</body></html>\n")
	return []byte(b.String())
}

// WriteSite writes the GitHub Pages site to dir: index.html (COVERAGE.md), COVERAGE.md, coverage.json and badges/<name>.json.
func WriteSite(root, dir string) error {
	if err := WriteDir(root, dir); err != nil {
		return err
	}
	md, err := os.ReadFile(filepath.Join(dir, "COVERAGE.md"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), HTML(md), 0o644); err != nil {
		return err
	}
	sum, err := BuildSummary(root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "badges"), 0o755); err != nil {
		return err
	}
	for name, bd := range Badges(sum) {
		data, err := json.Marshal(bd)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "badges", name+".json"), append(data, '\n'), 0o644); err != nil {
			return err
		}
	}
	return nil
}
