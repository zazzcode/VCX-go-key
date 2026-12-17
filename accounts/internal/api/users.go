package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// CurrentUser is the caller, from the credential the caller sent: the verified token names the caller, and the store
// answers the record.
func (s *Server) CurrentUser(ctx context.Context, req *accountsv1.CurrentUserRequest) (*accountsv1.User, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	return s.user(ctx, claims.Subject)
}

// GetUser is a user by identifier. It is an administrator's call: any other caller is refused before the identifier is
// read.
func (s *Server) GetUser(ctx context.Context, req *accountsv1.GetUserRequest) (*accountsv1.User, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	if claims.Role != string(labdata.RoleAdmin) {
		return nil, rpcauth.PermissionDenied()
	}
	return s.user(ctx, req.GetId())
}

// user is a user by identifier, as the API carries a user. A record the API cannot carry is a failure of the
// service's own, answered as one.
func (s *Server) user(ctx context.Context, id string) (*accountsv1.User, error) {
	record, err := s.store.User(ctx, id)
	switch {
	case errors.Is(err, store.ErrNoUser):
		return nil, rpcauth.NotFound("There is no user " + id)
	case err != nil:
		return nil, mappedError(ctx, err)
	}
	message, err := userMessage(record)
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return message, nil
}

// userMessage is a record of the store as the API carries a user. No password is on it, and each time is UTC.
func userMessage(record *store.User) (*accountsv1.User, error) {
	preferences, err := preferencesOf(record.Preferences)
	if err != nil {
		return nil, err
	}
	return &accountsv1.User{
		Id:          record.ID,
		Email:       record.Email,
		DisplayName: record.DisplayName,
		Role:        roleOf(record.Role),
		Preferences: &commonv1.Json{Value: preferences},
		AvatarUrl:   record.AvatarURL,
		CreatedAt:   timestamppb.New(record.CreatedAt.UTC()),
	}, nil
}

// preferencesOf is a record's preferences as the API's JSON carries them: an object whose values are what JSON has. A
// value of any other type is not carried, and the error names the reason without the value.
func preferencesOf(of bson.M) (*structpb.Value, error) {
	object, err := structpb.NewStruct(of)
	if err != nil {
		return nil, fmt.Errorf("a preference the API does not carry: %w", err)
	}
	return structpb.NewStructValue(object), nil
}

// stampOf is a moment of a record as the API carries it: always UTC.
func stampOf(when time.Time) *timestamppb.Timestamp {
	return timestamppb.New(when.UTC())
}

// roleOf is a role of the fake data as the API names it.
func roleOf(role labdata.Role) accountsv1.Role {
	switch role {
	case labdata.RoleAdmin:
		return accountsv1.Role_ROLE_ADMIN
	case labdata.RoleUser:
		return accountsv1.Role_ROLE_USER
	}
	return accountsv1.Role_ROLE_UNSPECIFIED
}
