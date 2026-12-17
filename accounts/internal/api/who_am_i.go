package api

import (
	"context"
	"errors"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/accounts/internal/tokens"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// WhoAmI is the caller a token of the service's own naming: the record as this service holds it.
func (s *Server) WhoAmI(ctx context.Context, req *accountsv1.WhoAmIRequest) (*accountsv1.UserRecord, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	return s.callerByOwnToken(ctx, tokens.Bearer(ctx))
}

// callerByOwnToken reads the bearer token with the service's own guard and answers the caller's record as it stands.
func (s *Server) callerByOwnToken(ctx context.Context, token string) (*accountsv1.UserRecord, error) {
	guard, err := s.legacyGuard()
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	claims, err := guard.Read(token)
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
	return userRecord(record, true)
}

// userRecord is a record of the store as whoAmI answers it: what the API carries of a user, and the password's hash
// with it when the record's own reader asks for the record as it stands.
func userRecord(record *store.User, withHash bool) (*accountsv1.UserRecord, error) {
	preferences, err := preferencesOf(record.Preferences)
	if err != nil {
		return nil, err
	}
	hash := ""
	if withHash {
		hash = record.PasswordHash
	}
	return &accountsv1.UserRecord{
		Id: record.ID, Email: record.Email, DisplayName: record.DisplayName, Role: roleOf(record.Role),
		PasswordHash: hash, Preferences: &commonv1.Json{Value: preferences}, AvatarUrl: record.AvatarURL,
		CreatedAt: stampOf(record.CreatedAt),
	}, nil
}
