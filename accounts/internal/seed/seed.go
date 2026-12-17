// Package seed holds the fake data of the service's store: what every start and every reset loads. The values are the
// first lab's (VCX-nestjs), so that a request written for one lab finds the same data in the other. All of it is
// invented; none of it is a real person's.
package seed

import (
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/zazzcode/VCX-go/accounts/internal/passwords"
	"github.com/zazzcode/VCX-go/accounts/internal/settings"
	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// start is the moment every record of the fake data is stamped with.
var start = labdata.Start

// preferences are every fake user's, as the first lab seeds them.
var preferences = bson.M{"theme": "dark", "language": "en", "currency": "USD", "marketingEmails": "false"}

// users is the fake data as the store holds it: the administrator and the five users of internal/labdata, each with a
// hash of the password the fake data gives (scrypt, over a salt fixed per user, so every run seeds the same bytes), the
// preferences, and the notification settings every user begins with.
func users() []store.User {
	records := make([]store.User, 0, len(labdata.Users()))
	for _, user := range labdata.Users() {
		records = append(records, store.User{
			ID: user.ID, Email: user.Email, DisplayName: user.DisplayName, Role: user.Role,
			PasswordHash:         passwords.Hash(user.Password, passwords.FixedSalt(user.ID)),
			Preferences:          maps.Clone(preferences),
			NotificationSettings: settings.Clone(),
			CreatedAt:            start, UpdatedAt: start,
		})
	}
	return records
}

// Put empties the store's collections and loads the fake data, files and records both. It answers how many user
// records the store holds again.
func Put(ctx context.Context, s *store.Store, dir string) (int, error) {
	records, err := s.LoadUsers(ctx, users())
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	documents, err := putDocuments(dir)
	if err != nil {
		return 0, fmt.Errorf("the fake data's files: %w", err)
	}
	if _, err := s.LoadDocuments(ctx, documents); err != nil {
		return 0, fmt.Errorf("the fake data's documents: %w", err)
	}
	if err := errors.Join(s.EmptySessions(ctx), s.EmptyFailures(ctx)); err != nil {
		return 0, err
	}
	return records, nil
}
