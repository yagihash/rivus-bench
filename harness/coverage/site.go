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
	n := c.Total - c.NA
	switch {
	case n <= 0:
		return "lightgrey"
	case c.Template == n:
		return "brightgreen"
	case c.Template*4 >= n*3:
		return "green"
	case c.Template*2 >= n:
		return "yellow"
	case c.Template*4 >= n:
		return "orange"
	}
	return "red"
}

// Badges returns the badges by file name (without .json): one per category for the grammar rows, and
// "<id>-traps" for a category that has trap rows.
func Badges(sum Summary) map[string]Badge {
	out := map[string]Badge{}
	for _, c := range sum.Categories {
		out[c.ID] = badge(c.ID, c.Grammar)
		if c.Trap.Total > 0 {
			out[c.ID+"-traps"] = badge(c.ID+" traps", c.Trap)
		}
	}
	return out
}

func badge(label string, c Counts) Badge {
	return Badge{1, label, fmt.Sprintf("%d/%d template, %d todo", c.Template, c.Total-c.NA, c.Todo), color(c)}
}

var codeSpan = regexp.MustCompile("`([^`]*)`")

func inline(s string) string {
	return codeSpan.ReplaceAllString(html.EscapeString(s), "<code>$1</code>")
}

func cells(line string) []string {
	parts := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// HTML renders COVERAGE.md (headings, paragraphs, code spans and pipe tables only) as one static page.
func HTML(md []byte) []byte {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\"><title>rivus-bench coverage</title>\n")
	b.WriteString("<style>body{font:14px/1.5 sans-serif;margin:2em}table{border-collapse:collapse}td,th{border:1px solid #ccc;padding:2px 6px;text-align:left}code{background:#f4f4f4}</style>\n</head><body>\n")
	inTable := false
	closeTable := func() {
		if inTable {
			b.WriteString("</tbody></table>\n")
			inTable = false
		}
	}
	for _, line := range strings.Split(string(md), "\n") {
		switch {
		case strings.HasPrefix(line, "|"):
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
			closeTable()
			b.WriteString("<p>" + inline(line) + "</p>\n")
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
