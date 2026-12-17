package reports

import "strings"

// Cell is one cell of a CSV the service builds: a cell that begins with =, +, - or @ is prefixed with an
// apostrophe, so that a value the caller stored is read as text wherever the file is opened.
func Cell(text string) string {
	if strings.HasPrefix(text, "=") || strings.HasPrefix(text, "+") || strings.HasPrefix(text, "-") || strings.HasPrefix(text, "@") {
		return "'" + text
	}
	return text
}
