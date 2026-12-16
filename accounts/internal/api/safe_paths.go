// key-only: accounts/internal/api/safe_paths.go

package api

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/zazzcode/VCX-go/accounts/internal/server"
	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// safeServer is the service's handlers with the safe path of each operation that has one. Every other method is the
// Server's own, reached through the embedding.
type safeServer struct {
	*Server
}

// CurrentUser is the caller, as the published method answers it: the safe path, which the pattern makes the same call.
func (s *safeServer) CurrentUser(ctx context.Context, req *accountsv1.CurrentUserRequest) (*accountsv1.User, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	return s.user(ctx, claims.Subject)
}

// WithSafePaths answers the options as the process is to run them, by its environment: as they came when the process runs
// vulnerable, and with the safe paths in place otherwise, every other field as it came. It is what the start names on its
// switch line, so it asks for nothing the start does not already hold. A value of the variable that is neither ends the
// process here, before anything listens; and so do handlers that are not the service's own, which no start gives.
func WithSafePaths(o server.Options, v labconfig.Values) server.Options {
	if labmode.Read(v) {
		slog.Info("accounts runs", "mode", labmode.Vulnerable)
		return o
	}
	handlers, ok := o.Accounts.(*Server)
	if !ok {
		slog.Error("accounts cannot start", "error", fmt.Errorf("the handlers are %T, and not the service's own", o.Accounts))
		os.Exit(1)
	}
	slog.Info("accounts runs", "mode", labmode.Safe)
	o.Accounts = &safeServer{Server: handlers}
	return o
}
