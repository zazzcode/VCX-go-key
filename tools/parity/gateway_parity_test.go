package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGatewayMatchesSnapshotWithoutStartingIt proves schema and route parity on every `go test` without starting any
// server: the gateway's schema is the pair gqlgen is configured with (gql/schema.graphql and gql/go-only.graphql), and
// its routes are read directly from gateway/server.NewMux via `gateway -print-routes`.
func TestGatewayMatchesSnapshotWithoutStartingIt(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), goBin, "run", "./cmd/gateway", "-print-routes")
	cmd.Dir = filepath.Join(root, "gateway")
	env := make([]string, 0, len(os.Environ())+1)
	for _, one := range os.Environ() {
		if !strings.HasPrefix(one, "GOWORK=") {
			env = append(env, one)
		}
	}
	cmd.Env = append(env, "GOWORK=off")
	// The routes are what the gateway wrote to its output stream alone: the go command writes to its error stream what
	// it downloads on a machine that holds none of it, and none of that is JSON.
	var routesJSON, problems bytes.Buffer
	cmd.Stdout, cmd.Stderr = &routesJSON, &problems
	if err := cmd.Run(); err != nil {
		t.Fatalf("gateway -print-routes: %v\n%s%s", err, routesJSON.String(), problems.String())
	}
	routesFile := filepath.Join(t.TempDir(), "gateway-routes.json")
	if err := os.WriteFile(routesFile, routesJSON.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	gqlDir := filepath.Join(root, "gql")
	var out bytes.Buffer
	exit := run(t.Context(), []string{
		"check",
		"-dir", gqlDir,
		"-schema", filepath.Join(gqlDir, schemaName),
		"-schema", filepath.Join(gqlDir, goOnlySchemaName),
		"-routes", routesFile,
	}, &out, &out)
	if exit != 0 {
		t.Fatalf("parity check exited %d:\n%s", exit, out.String())
	}
	for _, want := range []string{
		"schema: the gateway's and the snapshot's agree:",
		"5 set aside by go-only.graphql",
		"routes: the gateway's and the snapshot's agree:",
		"7 set aside by go-only-routes.txt",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("parity output missing %q:\n%s", want, out.String())
		}
	}
}
