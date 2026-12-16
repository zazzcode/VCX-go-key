package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/zazzcode/VCX-go/internal/labnet"
)

// askLimit is the most one answer may hold, in bytes: the first lab's documents are far below it.
const askLimit = 64 << 20

// A lab is the first lab running on the loopback, asked through a client of internal/labnet: every connection the
// client makes is made by the dialer of its record, and reaches no address but the lab's.
type lab struct {
	address string
	client  *http.Client
	record  *labnet.Recorder
}

// newLab is the lab at an address: http, on 127.0.0.1 and a port, with nothing after them.
func newLab(address string) (*lab, error) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("the address %q is not http on 127.0.0.1 and a port", address)
	}
	record := labnet.NewRecorder()
	origins, err := labnet.ParseOrigins([]string{address})
	if err != nil {
		return nil, err
	}
	return &lab{address: address, record: record, client: labnet.Guarded(record, origins...)}, nil
}

// ask makes one request to the lab and answers the status of its answer and its body. The body is JSON when there is
// one; accept is what the request asks for.
func (l *lab) ask(ctx context.Context, method, path, accept string, body []byte) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, l.address+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", accept)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	answer, err := l.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer answer.Body.Close()
	data, err := io.ReadAll(io.LimitReader(answer.Body, askLimit))
	return answer.StatusCode, data, err
}

// introspectionQuery asks a server for its whole schema: the standard query, with the deprecated marked.
const introspectionQuery = `query ParityIntrospection {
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
        ofType { kind name ofType { kind name ofType { kind name ofType { kind name } } } }
      }
    }
  }
}`
