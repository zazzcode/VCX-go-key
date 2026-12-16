// key-only: tools/publish/rules.go

package main

import "github.com/zazzcode/VCX-go/internal/launcher/marks"

// ReadmeWeaknessesMarker is the placeholder line in application/README.md where make writes the weakness list rendered
// from catalog/catalog.json (000a D-18).
const ReadmeWeaknessesMarker = "<!-- publish:weaknesses -->"

// What a file of the key carries, and which files the key keeps for itself, are read in marks, the one package that
// defines them: the publication is one reader of it, and the check of the ground truth another. This file keeps the two
// names the publication reads them by besides the lines of a file.
var (
	// ApplicationFiles are the six files of VCX-go that live under application/ in the key and replace the key's own
	// root files in the published tree (000a D-14).
	ApplicationFiles = marks.ApplicationFiles
)
