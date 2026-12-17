// Package api holds the service's handlers: one method of *Server for each RPC the service serves, its own two and the
// lab's two. A handler is thin: it validates its request, makes one call for the work, and maps what comes back.
package api

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"buf.build/go/protovalidate"
	"google.golang.org/protobuf/proto"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/accounts/internal/tokens"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// storeName is how an entry of health names the store: by its engine's name.
const storeName = "mongodb"

// Options are what the service's handlers are made with.
type Options struct {
	// Store is the service's store.
	Store *store.Store
	// Secret is the run's secret, with which the service's own tokens are read.
	Secret []byte
	// Documents is the directory the users' documents live under.
	Documents string
	// HTTP is the client the service's own reads of the outside make: the guarded one.
	HTTP *http.Client
}

// A Server is what every handler of the service is a method of. It holds what a handler needs and nothing of a request:
// two calls share nothing on it but the store.
type Server struct {
	accountsv1.UnimplementedAccountsServer
	commonv1.UnimplementedLabServer

	store     *store.Store
	validator protovalidate.Validator
	options   Options

	keysOnce sync.Once
	keys     *keyMaterial
	keysErr  error

	legacyOnce sync.Once
	legacy     *tokens.Legacy

	verifyOnce   sync.Once
	verifierHeld *rpcauth.Verifier
}

// keyMaterial is this run's key pair: the private half the service keeps, and the public half it publishes.
type keyMaterial struct {
	private *rsa.PrivateKey
	public  []byte
}

// legacyGuard is the service's own reader of tokens, made once on the run's word and the key this run published.
func (s *Server) legacyGuard() (*tokens.Legacy, error) {
	var err error
	s.legacyOnce.Do(func() {
		var key *keyMaterial
		if key, err = s.keyPair(); err == nil {
			s.legacy = tokens.NewLegacy(s.options.Secret, key.public)
		}
	})
	return s.legacy, err
}

// Verifier is the reader of the callers' tokens: the run's secret, and the store's word on a token's session. It is
// what the server's identity chain reads with, and what a handler that reads a bearer token itself reads with.
func (s *Server) Verifier() *rpcauth.Verifier {
	s.verifyOnce.Do(func() {
		s.verifierHeld = rpcauth.NewVerifier(s.options.Secret, func(ctx context.Context, id string) (bool, error) {
			return s.store.SessionLive(ctx, id)
		})
	})
	return s.verifierHeld
}

// New makes the service's handlers over the store and what else the start gives them.
func New(o Options) (*Server, error) {
	validator, err := protovalidate.New()
	if err != nil {
		return nil, fmt.Errorf("accounts: the validator of requests: %w", err)
	}
	return &Server{store: o.Store, validator: validator, options: o}, nil
}

// validate is what a handler answers first of a request its rules refuse: InvalidArgument, with each rule it broke. A
// rule that cannot be read is a failure of the service's own, and the request is not served either.
func (s *Server) validate(ctx context.Context, req proto.Message) error {
	err := s.validator.Validate(req)
	var broken *protovalidate.ValidationError
	if !errors.As(err, &broken) {
		if err == nil {
			return nil
		}
		return rpcauth.Internal(ctx, err)
	}
	messages := make([]string, len(broken.Violations))
	for i, one := range broken.Violations {
		messages[i] = one.String()
	}
	return rpcauth.InvalidArgument(strings.Join(messages, "; "))
}
