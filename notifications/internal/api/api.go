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
	"github.com/zazzcode/VCX-go/notifications/internal/store"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// storeName is how an entry of health names the store: by its engine's name.
const storeName = "sqlite"

// A Server is what every handler of the service is a method of. It holds what a handler needs and nothing of a request:
// two calls share nothing on it but the store.
type Server struct {
	notificationsv1.UnimplementedNotificationsServer
	commonv1.UnimplementedLabServer

	store     *store.Store
	validator protovalidate.Validator
	// receiver is where the lab's webhook receiver listens: the origin the fake data's webhook URLs name.
	receiver string
}

// New makes the service's handlers over the store, the webhooks naming the receiver given.
func New(s *store.Store, receiver string) (*Server, error) {
	validator, err := protovalidate.New()
	if err != nil {
		return nil, fmt.Errorf("notifications: the validator of requests: %w", err)
	}
	return &Server{store: s, validator: validator, receiver: receiver}, nil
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
