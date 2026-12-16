package test

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/gateway/server"
	"github.com/zazzcode/VCX-go/internal/labdata"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// fullIntrospectionQuery asks the started gateway for its complete schema via GraphQL introspection.
const fullIntrospectionQuery = `query ParityIntrospection {
  __schema {
    queryType { name }
    mutationType { name }
    subscriptionType { name }
    types { ...FullType }
    directives { name description locations args(includeDeprecated: true) { ...InputValue } }
  }
}
fragment FullType on __Type {
  kind
  name
  description
  fields(includeDeprecated: true) {
    name
    description
    args(includeDeprecated: true) { ...InputValue }
    type { ...TypeRef }
    isDeprecated
    deprecationReason
  }
  inputFields(includeDeprecated: true) { ...InputValue }
  interfaces { ...TypeRef }
  enumValues(includeDeprecated: true) {
    name
    description
    isDeprecated
    deprecationReason
  }
  possibleTypes { ...TypeRef }
}
fragment InputValue on __InputValue {
  name
  description
  type { ...TypeRef }
  defaultValue
}
fragment TypeRef on __Type {
  kind
  name
  ofType {
    kind
    name
    ofType {
      kind
      name
      ofType {
        kind
        name
        ofType {
          kind
          name
          ofType {
            kind
            name
            ofType {
              kind
              name
              ofType {
                kind
                name
              }
            }
          }
        }
      }
    }
  }
}`

// TestStartedGatewayMatchesSnapshotByIntrospection proves parity against a live started gateway: asks POST /graphql for
// introspection with an admin token, writes the answer beside server.NewMux's route list, and asserts `go tool parity
// check` exits 0.
func TestStartedGatewayMatchesSnapshotByIntrospection(t *testing.T) {
	r := startGateway(t)
	adminToken, err := r.Token("u-admin", string(labdata.RoleAdmin))
	if err != nil {
		t.Fatal(err)
	}

	reqBody, err := json.Marshal(map[string]string{
		"operationName": "ParityIntrospection",
		"query":         fullIntrospectionQuery,
	})
	if err != nil {
		t.Fatal(err)
	}
	r.accounts.ResetCalls()
	code, _, introJSON := r.doRequest(t, t.Context(), http.MethodPost, "/graphql", map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + adminToken,
	}, reqBody)
	if code != http.StatusOK {
		t.Fatalf("admin introspection HTTP %d: %s", code, introJSON)
	}
	// The administrator is asked once for the one introspection.
	if calls := r.accounts.Arrivals(accountsv1.Accounts_CurrentUser_FullMethodName); calls != 1 {
		t.Errorf("the introspection asked accounts.CurrentUser %d times; once was expected", calls)
	}

	r.closed(t)

	dir := t.TempDir()
	introPath := filepath.Join(dir, "introspection.json")
	if err := os.WriteFile(introPath, introJSON, 0o644); err != nil {
		t.Fatal(err)
	}
	_, routes := server.NewMux(server.Dependencies{})
	routesBytes, err := json.MarshalIndent(map[string]any{"routes": routes}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	routesPath := filepath.Join(dir, "routes.json")
	if err := os.WriteFile(routesPath, routesBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), goBin, "tool", "parity", "check",
		"-dir", filepath.Join(root, "gql"),
		"-schema", introPath,
		"-routes", routesPath,
	)
	cmd.Dir = root
	env := make([]string, 0, len(os.Environ())+1)
	for _, one := range os.Environ() {
		if !strings.HasPrefix(one, "GOWORK=") {
			env = append(env, one)
		}
	}
	cmd.Env = append(env, "GOWORK=off")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go tool parity check failed: %v\n%s", err, out)
	}
	text := string(out)
	for _, want := range []string{
		"schema: the gateway's and the snapshot's agree:",
		"5 set aside by go-only.graphql",
		"routes: the gateway's and the snapshot's agree:",
		"7 set aside by go-only-routes.txt",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("parity check output missing %q:\n%s", want, text)
		}
	}
}
