// Package seed holds the fake data of the service's store: what every start and every reset loads. The values are the
// first lab's (VCX-nestjs), so that a request written for one lab finds the same data in the other. All of it is
// invented; none of it is a real person's.
package seed

import (
	"context"
	"fmt"
	"maps"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// preferences are every fake user's, as the first lab seeds them.
var preferences = bson.M{"theme": "dark", "language": "en", "currency": "USD", "marketingEmails": "false"}

// users is the fake data as the store holds it: the administrator and the five users of internal/labdata, each stamped
// with the one moment every record of the fake data carries.
func users() []store.User {
	records := []store.User{}
	for _, user := range labdata.Users() {
		records = append(records, store.User{
			ID: user.ID, Email: user.Email, DisplayName: user.DisplayName, Role: user.Role,
			Preferences: maps.Clone(preferences),
			CreatedAt:   labdata.Start, UpdatedAt: labdata.Start,
		})
	}
	return records
}

// Put empties the store's collections and loads the fake data. It answers how many records the store holds again.
func Put(ctx context.Context, s *store.Store) (int, error) {
	records, err := s.LoadUsers(ctx, users())
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	return records, nil
}
