// key-only: tools/groundtruth/written.go

package groundtruth

import (
	"bytes"
	"encoding/json"
)

// Written encodes a value as an expected file is written: indented by two spaces, with the characters a document may
// name left as they are, and a newline at the end. A value that cannot be so encoded ends the program with the reason:
// the values are the tools' own, and none of them cannot be.
func Written(value any) []byte {
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		panic("groundtruth: a value that cannot be encoded: " + err.Error())
	}
	return b.Bytes()
}
