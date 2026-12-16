// Package seed holds the fake data of the service's store: what every start and every reset loads. The values are the
// first lab's (VCX-nestjs), so that a request written for one lab finds the same data in the other.
package seed

import (
	"context"
	"fmt"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
)

// The fake data's one announcement, as the first lab seeds it: the administrator's welcome to the lab.
const (
	welcomeTitle = "Welcome to VCX"
	welcomeBody  = "This is a sample exchange. Every account and every coin on it is invented."
)

// announcements is the fake data as the store holds it: the welcome, the first row, stamped with the one moment every
// record of the fake data carries, and not sent.
func announcements() []store.Announcement {
	return []store.Announcement{{ID: 1, Title: welcomeTitle, Body: welcomeBody, AuthorID: "u-admin", CreatedAt: labdata.Start}}
}

// Put empties the store's tables and loads the fake data. It answers how many records the store holds again.
func Put(ctx context.Context, s *store.Store) (int, error) {
	records, err := s.LoadAnnouncements(ctx, announcements())
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	return records, nil
}
