// Package api holds the service's handlers: one method of *Server for each RPC the service serves, its own and the
// lab's two. A handler is thin: it validates its request, makes one call for the work, and maps what comes back.
package api

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"buf.build/go/protovalidate"
	"google.golang.org/protobuf/proto"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/reports"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// storeName is how an entry of health names the store: by its engine's name.
const storeName = "mysql"

// A Server is what every handler of the service is a method of. It holds what a handler needs and nothing of a request:
// two calls share nothing on it but the store and the reports.
type Server struct {
	tradingv1.UnimplementedTradingServer
	commonv1.UnimplementedLabServer

	store     *store.Store
	files     *reports.Files
	validator protovalidate.Validator
}

// New makes the service's handlers over the store and the reports directory.
func New(s *store.Store, files *reports.Files) (*Server, error) {
	validator, err := protovalidate.New()
	if err != nil {
		return nil, fmt.Errorf("trading: the validator of requests: %w", err)
	}
	return &Server{store: s, files: files, validator: validator}, nil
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
