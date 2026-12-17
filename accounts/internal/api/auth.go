package api

import (
	"context"

	"github.com/zazzcode/VCX-go/accounts/internal/seed"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// PublicKey is the public half of the key pair this run made, as PEM text. It is what a client of the service's own
// tokens reads them with; nothing of the private half leaves the process.
func (s *Server) PublicKey(ctx context.Context, req *accountsv1.PublicKeyRequest) (*accountsv1.PublicKeyReply, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	key, err := s.keyPair()
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return &accountsv1.PublicKeyReply{Pem: string(key.public)}, nil
}

// keyPair is this run's pair, made once, on the first call that asks for it.
func (s *Server) keyPair() (*keyMaterial, error) {
	s.keysOnce.Do(func() {
		private, err := seed.NewKey()
		if err == nil {
			var public []byte
			if public, err = seed.PublicPEM(private); err == nil {
				s.keys = &keyMaterial{private: private, public: public}
			}
		}
		s.keysErr = err
	})
	return s.keys, s.keysErr
}
