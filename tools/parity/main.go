// Command parity keeps what the gateway serves the first lab's, VCX-nestjs's: its schema and its routes.
//
//	go tool parity snapshot -url http://127.0.0.1:3000 -commit <the commit VCX-nestjs runs at>
//
// snapshot asks a VCX-nestjs that runs on the loopback what it serves, and writes it under gql/, the folder -dir
// names, in three files that each carry the commit: schema.graphql, the schema printed from the answer;
// vcx-nestjs.introspection.json, the answer to the introspection query; vcx-nestjs.routes.json, every route of its
// OpenAPI document and the two of its GraphQL endpoint. The tool writes these three files, and nothing else does.
//
// The exit is 0 when the three files are written, and 2 when something could not be asked or written.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the command args name.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: go tool parity snapshot")
		return 2
	}
	var status int
	var err error
	switch args[0] {
	case "snapshot":
		status, err = takeSnapshot(ctx, args[1:], stdout, stderr)
	default:
		err = fmt.Errorf("no command %q: snapshot", args[0])
	}
	if err != nil {
		fmt.Fprintln(stderr, "parity:", err)
		return 2
	}
	return status
}

// writeFile writes a file under a folder it makes when it is not there.
func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
