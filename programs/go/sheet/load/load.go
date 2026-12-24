// Package load reads the lines of a comma separated file into a sheet.
package load

import (
	"errors"
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
)

// Split cuts a line into its fields. A field in double quotes may hold commas, and a doubled quote stands for one.
func Split(line string) ([]string, error) {
	var fields []string
	var field strings.Builder
	quoted := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case quoted && c == '"' && i+1 < len(line) && line[i+1] == '"':
			field.WriteByte('"')
			i++
		case c == '"':
			quoted = !quoted
		case c == ',' && !quoted:
			fields = append(fields, field.String())
			field.Reset()
		default:
			field.WriteByte(c)
		}
	}
	if quoted {
		return nil, errors.New("open quote in " + line)
	}
	return append(fields, field.String()), nil
}

// Lines puts the fields of each line into a row of its own, from the cell at, and hands a line that cannot be read to reject.
func Lines(lines []string, at cell.Ref, put func(name, input string), reject func(text string)) {
	for row, line := range lines {
		fields, err := Split(line)
		if err != nil {
			reject(err.Error())
			continue
		}
		for col, field := range fields {
			put(cell.Ref{Col: at.Col + col, Row: at.Row + row}.Name(), field)
		}
	}
}
