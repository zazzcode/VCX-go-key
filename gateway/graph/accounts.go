package graph

import (
	"context"

	"github.com/zazzcode/VCX-go/gateway/clients"
	"github.com/zazzcode/VCX-go/gateway/graph/generated"
	"github.com/zazzcode/VCX-go/gateway/graph/scalar"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// me resolves Query.me by calling accounts.CurrentUser.
func (r *Resolver) me(ctx context.Context) (*generated.User, error) {
	var reply accountsv1.User
	if err := clients.GraphCall(ctx, r.Clients.Accounts, accountsv1.Accounts_CurrentUser_FullMethodName, &accountsv1.CurrentUserRequest{}, &reply); err != nil {
		return nil, err
	}
	return mapUser(&reply), nil
}

// user resolves Query.user(id) by calling accounts.GetUser.
func (r *Resolver) user(ctx context.Context, id string) (*generated.User, error) {
	var reply accountsv1.User
	if err := clients.GraphCall(ctx, r.Clients.Accounts, accountsv1.Accounts_GetUser_FullMethodName, &accountsv1.GetUserRequest{Id: id}, &reply); err != nil {
		return nil, err
	}
	return mapUser(&reply), nil
}

// mapUser converts a proto User into the GraphQL User shape.
func mapUser(u *accountsv1.User) *generated.User {
	var avatar *string
	if v := u.GetAvatarUrl(); v != "" {
		avatar = &v
	}
	var prefs any = map[string]any{}
	if p := u.GetPreferences().GetValue(); p != nil {
		prefs = p.AsInterface()
	}
	var createdAt scalar.DateTime
	if ts := u.GetCreatedAt(); ts != nil {
		createdAt = scalar.DateTime(ts.AsTime().UTC())
	}
	return &generated.User{
		ID:          u.GetId(),
		Email:       u.GetEmail(),
		DisplayName: u.GetDisplayName(),
		Role:        mapRole(u.GetRole()),
		Preferences: prefs,
		AvatarURL:   avatar,
		CreatedAt:   createdAt,
	}
}

func mapRole(role accountsv1.Role) generated.Role {
	switch role {
	case accountsv1.Role_ROLE_ADMIN:
		return generated.RoleAdmin
	default:
		return generated.RoleUser
	}
}
