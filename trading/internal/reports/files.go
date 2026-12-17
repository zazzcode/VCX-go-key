// Package reports holds the report files the service builds and reads back, under the run's reports directory:
// every name is opened through os.Root, so a name that leaves the directory is refused whatever it names.
package reports

import (
	"fmt"
	"io"
	"os"
)

// A Files is the reports directory of a run, opened once.
type Files struct {
	dir  string
	root *os.Root
}

// Open makes the reports directory when it is not there and answers its files.
func Open(dir string) (*Files, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("reports: the directory: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("reports: the directory: %w", err)
	}
	return &Files{dir: dir, root: root}, nil
}

// Dir is where the files live.
func (f *Files) Dir() string {
	return f.dir
}

// Write stores the bytes under the name, through the root: a name that leaves the directory is refused, and the
// file is written for the service alone.
func (f *Files) Write(name string, content []byte) error {
	file, err := f.root.Create(name)
	if err != nil {
		return fmt.Errorf("reports: the name %s: %w", name, err)
	}
	if _, err := file.Write(content); err != nil {
		file.Close()
		return fmt.Errorf("reports: the name %s: %w", name, err)
	}
	return file.Close()
}

// Bytes reads the bytes stored under the name, through the root: a name that leaves the directory is refused.
func (f *Files) Bytes(name string) ([]byte, error) {
	file, err := f.root.Open(name)
	if err != nil {
		return nil, fmt.Errorf("reports: the name %s: %w", name, err)
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("reports: the name %s: %w", name, err)
	}
	return content, nil
}
