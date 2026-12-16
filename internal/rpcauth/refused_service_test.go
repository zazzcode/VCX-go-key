// key-only: internal/rpcauth/refused_service_test.go

package rpcauth

import (
	"bytes"
	"context"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"google.golang.org/grpc"

	"github.com/zazzcode/VCX-go/internal/labtls"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// panicText is what a handler that panics says: a secret of the stack, which no answer may carry and the log must.
const panicText = "a secret of the stack: nobody@example.invalid"

// A refusedLab is a lab with what the proof of a refusal needs: the service of the test with a handler that panics,
// unary and stream alike, and a method with no row; the certificate of the tool, which no row of the other methods
// lists; and the log of the handlers, kept to be read.
type refusedLab struct {
	*lab
	logs *bytes.Buffer
}

// startRefused is a refusedLab on the loopback, stopped when the test ends.
func startRefused(t *testing.T) *refusedLab {
	t.Helper()
	r := &refusedLab{lab: serve(t, refusedDesc(), refusedTable(), []labtls.Name{labtls.Accounts, listed, public, labtls.Tool})}
	r.logs = &bytes.Buffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(r.logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return r
}

// refusedDesc is the service of the test with two more methods: one whose handler panics, and one with no row.
func refusedDesc() *grpc.ServiceDesc {
	desc := serviceDesc
	desc.Methods = append(slices.Clone(serviceDesc.Methods),
		unaryHandler("Panic", panicking),
		unaryHandler("Orphan", (*things).call),
	)
	desc.Streams = append(slices.Clone(serviceDesc.Streams),
		streamHandler("PanicStream", panickingStream),
		streamHandler("OrphanStream", (*things).stream),
	)
	return &desc
}

// refusedTable is the table of the test with a row for each method whose handler panics; the method with no row has none.
func refusedTable() Table {
	rows := make(Table, len(table)+2)
	maps.Copy(rows, table)
	rows[service+"Panic"] = Rule{Callers: []labtls.Name{listed}}
	rows[service+"PanicStream"] = Rule{Callers: []labtls.Name{listed}}
	return rows
}

func panicking(*things, context.Context) (*commonv1.HealthResponse, error) {
	panic(panicText)
}

func panickingStream(*things, grpc.ServerStream) error {
	panic(panicText)
}
