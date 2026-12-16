// key-only: tools/groundtruth/snapshot.go

// Package groundtruth holds what the tools of the expected files share: the environment a command of theirs runs in,
// the shape of the expected findings of the dependency scanner and how that file is read, and how an expected file is
// written. The tools that write and check those files are the key's alone, and so is this package: it is published
// nowhere.
package groundtruth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// A Row is one advisory of one dependency of one module of the repository, as the snapshot holds it.
type Row struct {
	Module       string `json:"module"`          // the dependency's module path; the standard library is stdlib
	Version      string `json:"version"`         // the version the dependency is at: v4.5.0, and go1.27.3 for the standard library
	Advisory     string `json:"advisory"`        // the advisory's ID, as GO-2024-3250
	Fixed        string `json:"fixed,omitempty"` // the version that fixes it; nothing when none is known
	Reachability string `json:"reachability"`    // called, imported or required
}

// A Snapshot is the file of the expected findings of the dependency scanner: for each module of the repository, by its
// path from the root and with "." for the root itself, its rows in order; and the rows let go by name, in order.
type Snapshot struct {
	Modules map[string][]Row `json:"modules"`
	Retired []LetGo          `json:"retired"`
}

// A LetGo is a row that was let go by name, with the module of the repository it was in.
type LetGo struct {
	In string `json:"in"` // the module of the repository, by its path from the root
	Row
}

// ReadSnapshot is the snapshot in the file, and whether the file is there. One that is there and cannot be read is an
// error, and one that is not what the audit writes is another; the error names neither the file nor the tool, for the
// caller does. A list or a map the file leaves out is read as an empty one. A context that has ended is answered with
// its error before the file system is read.
func ReadSnapshot(ctx context.Context, file string) (snapshot *Snapshot, there bool, err error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, fmt.Errorf("cannot be read: %w", err)
	}
	var read Snapshot
	if err := json.Unmarshal(data, &read); err != nil {
		return nil, true, fmt.Errorf("is not what audit update writes: %w", err)
	}
	if read.Modules == nil {
		read.Modules = map[string][]Row{}
	}
	if read.Retired == nil {
		read.Retired = []LetGo{}
	}
	for module, rows := range read.Modules {
		if rows == nil {
			read.Modules[module] = []Row{}
		}
	}
	return &read, true, nil
}
