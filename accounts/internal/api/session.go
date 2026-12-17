package api

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// CreateSession opens a session for the caller and answers its token: one the service itself signs with the key this
// run made, readable by the public half it publishes.
func (s *Server) CreateSession(ctx context.Context, req *accountsv1.CreateSessionRequest) (*accountsv1.CreateSessionReply, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	key, err := s.keyPair()
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	record, err := s.store.OpenSession(ctx, claims.Subject)
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	now := time.Now()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub": claims.Subject, "sid": record.ID, "role": claims.Role,
		"iat": now.Unix(), "exp": record.ExpiresAt.Unix(),
	}).SignedString(key.private)
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return &accountsv1.CreateSessionReply{Token: signed, Session: sessionMessage(record)}, nil
}

// SessionInfo is the session a token of the service's own naming: the token is read with the key the service
// published, by the one method that key is for, and the session's record answers.
func (s *Server) SessionInfo(ctx context.Context, req *accountsv1.SessionInfoRequest) (*accountsv1.Session, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, err := s.readOwnToken(req.GetToken())
	if err != nil {
		return nil, rpcauth.Unauthenticated()
	}
	record, err := s.store.Session(ctx, claims.Session)
	switch {
	case errors.Is(err, store.ErrNoSession):
		return nil, rpcauth.NotFound("There is no session of that token")
	case err != nil:
		return nil, mappedError(ctx, err)
	}
	return sessionMessage(record), nil
}

// readOwnToken reads a token the service itself signs: RS256, with the key this run made, and no other method.
func (s *Server) readOwnToken(token string) (*rpcauth.Claims, error) {
	key, err := s.keyPair()
	if err != nil {
		return nil, err
	}
	var bearer struct {
		jwt.RegisteredClaims
		SessionID string `json:"sid"`
		Role      string `json:"role"`
	}
	parsed, err := jwt.NewParser(jwt.WithValidMethods([]string{"RS256"}), jwt.WithExpirationRequired()).
		ParseWithClaims(token, &bearer, func(*jwt.Token) (any, error) { return &key.private.PublicKey, nil })
	if err != nil || !parsed.Valid || bearer.Subject == "" {
		return nil, rpcauth.Unauthenticated()
	}
	return &rpcauth.Claims{
		Subject: bearer.Subject, Session: bearer.SessionID, Role: bearer.Role, ExpiresAt: bearer.ExpiresAt.Time.UTC(),
	}, nil
}

// sessionMessage is a record of the store as the API carries a session.
func sessionMessage(record *store.Session) *accountsv1.Session {
	message := &accountsv1.Session{
		Id: record.ID, UserId: record.UserID, CreatedAt: stampOf(record.CreatedAt), ExpiresAt: stampOf(record.ExpiresAt),
	}
	if !record.RevokedAt.IsZero() {
		message.RevokedAt = stampOf(record.RevokedAt)
	}
	return message
}
