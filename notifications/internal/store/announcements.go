package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// createAnnouncements makes the announcements table when it is not there, as the first lab's entity has it.
const createAnnouncements = "" +
	"CREATE TABLE IF NOT EXISTS announcements (" +
	"id INTEGER PRIMARY KEY AUTOINCREMENT," +
	"title varchar(200) NOT NULL," +
	"body text NOT NULL," +
	"authorId varchar(26) NOT NULL," +
	"createdAt datetime NOT NULL," +
	"sentAt datetime NULL)"

// An Announcement is a row of the announcements table: the notice, who wrote it, when, and when it was sent, which is
// absent until it is.
type Announcement struct {
	ID        int64
	Title     string
	Body      string
	AuthorID  string
	CreatedAt time.Time
	SentAt    sql.NullTime
}

// makeAnnouncements makes the announcements table when it is not there.
func (s *Store) makeAnnouncements(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, createAnnouncements)
	return err
}

// makeTables makes the four tables the store reads and writes when they are not there, with their indexes: the
// announcements, the alerts, the deliveries and the settings.
func (s *Store) makeTables(ctx context.Context) error {
	for _, make := range []func(context.Context) error{s.makeAnnouncements, s.makeAlerts, s.makeDeliveries, s.makeUserSettings} {
		if err := make(ctx); err != nil {
			return err
		}
	}
	return nil
}

// List is a page of the announcements by identifier: at most limit of them from the offset-th, and the first fifty
// when the limit is zero.
func (s *Store) List(ctx context.Context, limit, offset int32) ([]Announcement, error) {
	if limit == 0 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, title, body, authorId, createdAt, sentAt FROM announcements ORDER BY id LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		return nil, fmt.Errorf("store: reading the announcements: %w", err)
	}
	defer rows.Close()
	var announcements []Announcement
	for rows.Next() {
		announcement, err := scanAnnouncement(rows)
		if err != nil {
			return nil, err
		}
		announcements = append(announcements, announcement)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the announcements: %w", err)
	}
	return announcements, nil
}

// scanAnnouncement is one row as an announcement. The moments are read as they were written.
func scanAnnouncement(rows *sql.Rows) (Announcement, error) {
	var announcement Announcement
	var created, sent sql.NullString
	if err := rows.Scan(&announcement.ID, &announcement.Title, &announcement.Body, &announcement.AuthorID, &created, &sent); err != nil {
		return announcement, fmt.Errorf("store: reading an announcement: %w", err)
	}
	made, err := at(created.String)
	if err != nil {
		return announcement, fmt.Errorf("store: an announcement's moment: %w", err)
	}
	announcement.CreatedAt = made
	if sent.Valid {
		moment, err := at(sent.String)
		if err != nil {
			return announcement, fmt.Errorf("store: an announcement's sending: %w", err)
		}
		announcement.SentAt = sql.NullTime{Time: moment, Valid: true}
	}
	return announcement, nil
}

// LoadAnnouncements empties the announcements table and writes the announcements given, with the identifiers they
// carry: what every start and every reset does. SQLite counts a generated identifier past the rows it deleted, so the
// counter is brought back with the rows, and an announcement written after a load takes the identifier it would have
// taken on the first. It answers how many rows the table holds after it, in one transaction.
func (s *Store) LoadAnnouncements(ctx context.Context, announcements []Announcement) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: writing the announcements: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM announcements"); err != nil {
		return 0, fmt.Errorf("store: emptying the announcements: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sqlite_sequence WHERE name = 'announcements'"); err != nil {
		return 0, fmt.Errorf("store: the counter of identifiers: %w", err)
	}
	for _, announcement := range announcements {
		var sent any
		if announcement.SentAt.Valid {
			sent = moment(announcement.SentAt.Time)
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO announcements (id, title, body, authorId, createdAt, sentAt) VALUES (?, ?, ?, ?, ?, ?)",
			announcement.ID, announcement.Title, announcement.Body, announcement.AuthorID, moment(announcement.CreatedAt), sent); err != nil {
			return 0, fmt.Errorf("store: writing the announcements: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: writing the announcements: %w", err)
	}
	return len(announcements), nil
}
