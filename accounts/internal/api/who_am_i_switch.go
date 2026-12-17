// key-only: accounts/internal/api/who_am_i_switch.go

package api

import (
	"context"
	"errors"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/accounts/internal/tokens"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// WhoAmIAsCurrentUser is whoAmI answered as me answers it: AUTH-001's counterpart's technique, the bearer token read
// with the run's word by the verifier the identity chain reads with, and the caller's own record as the API carries a
// user, no hash on it. CRYPTO-003's payload falls here too: a token signed with a word the run did not give is not
// signed with the run's word.
func WhoAmIAsCurrentUser(ctx context.Context, s *Server, req *accountsv1.WhoAmIRequest) (*accountsv1.UserRecord, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, err := s.Verifier().Verify(ctx, tokens.Bearer(ctx))
	if err != nil {
		return nil, rpcauth.Unauthenticated()
	}
	record, err := s.store.User(ctx, claims.Subject)
	switch {
	case errors.Is(err, store.ErrNoUser):
		return nil, rpcauth.NotFound("There is no user " + claims.Subject)
	case err != nil:
		return nil, mappedError(ctx, err)
	}
	return userRecord(record, false)
}

// WhoAmI is the safe path of whoAmI: AUTH-001's and CRYPTO-003's counterpart's technique, as the adapter above holds it.
func (s *safeServer) WhoAmI(ctx context.Context, req *accountsv1.WhoAmIRequest) (*accountsv1.UserRecord, error) {
	return WhoAmIAsCurrentUser(ctx, s.Server, req)
}
