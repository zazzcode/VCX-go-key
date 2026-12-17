package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// createUserSettings makes the user_settings table when it is not there, as the first lab's entity has it: a user's
// channels and webhook, one row a user, and the secret that signs the webhook's deliveries, sealed as the store keeps
// it.
const createUserSettings = "" +
	"CREATE TABLE IF NOT EXISTS user_settings (" +
	"userId varchar(26) PRIMARY KEY," +
	"webhookUrl varchar(2048) NULL," +
	"email boolean NOT NULL," +
	"sms boolean NOT NULL," +
	"webhook boolean NOT NULL," +
	"webhookSecret varchar(512) NULL," +
	"updatedAt datetime NOT NULL)"

// ErrNoSettings say a user's settings are not there.
var ErrNoSettings = errors.New("store: no settings of the user")

// Settings is a row of the user_settings table.
type Settings struct {
	UserID        string
	WebhookURL    sql.NullString
	Email         bool
	SMS           bool
	Webhook       bool
	WebhookSecret sql.NullString // sealed, as the API carries it
	UpdatedAt     time.Time
}

// makeUserSettings makes the user_settings table when it is not there.
func (s *Store) makeUserSettings(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, createUserSettings)
	return err
}

// SettingsOfUser is one user's settings.
func (s *Store) SettingsOfUser(ctx context.Context, userID string) (Settings, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT userId, webhookUrl, email, sms, webhook, webhookSecret, updatedAt FROM user_settings WHERE userId = ?", userID)
	if err != nil {
		return Settings{}, fmt.Errorf("store: reading the settings: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return Settings{}, fmt.Errorf("%w: %s", ErrNoSettings, userID)
	}
	settings, err := scanSettings(rows)
	if err != nil {
		return Settings{}, err
	}
	return settings, rows.Err()
}

// SaveSettings writes one user's settings whole: what every setter ends in, the moment written with it.
func (s *Store) SaveSettings(ctx context.Context, settings Settings) (Settings, error) {
	settings.UpdatedAt = time.Now()
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO user_settings (userId, webhookUrl, email, sms, webhook, webhookSecret, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?) "+
			"ON CONFLICT (userId) DO UPDATE SET webhookUrl = excluded.webhookUrl, email = excluded.email, sms = excluded.sms, "+
			"webhook = excluded.webhook, webhookSecret = excluded.webhookSecret, updatedAt = excluded.updatedAt",
		settings.UserID, nullString(settings.WebhookURL), settings.Email, settings.SMS, settings.Webhook,
		nullString(settings.WebhookSecret), moment(settings.UpdatedAt)); err != nil {
		return Settings{}, fmt.Errorf("store: writing the settings: %w", err)
	}
	return settings, nil
}

// LoadSettings empties the user_settings table and writes the settings given: what every start and every reset does.
// It answers how many rows the table holds after it, in one transaction.
func (s *Store) LoadSettings(ctx context.Context, settings []Settings) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: writing the settings: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM user_settings"); err != nil {
		return 0, fmt.Errorf("store: emptying the settings: %w", err)
	}
	for _, settings := range settings {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO user_settings (userId, webhookUrl, email, sms, webhook, webhookSecret, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?)",
			settings.UserID, nullString(settings.WebhookURL), settings.Email, settings.SMS, settings.Webhook,
			nullString(settings.WebhookSecret), moment(settings.UpdatedAt)); err != nil {
			return 0, fmt.Errorf("store: writing the settings: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: writing the settings: %w", err)
	}
	return len(settings), nil
}

// scanSettings is one row as settings. The moment is read as it was written.
func scanSettings(rows *sql.Rows) (Settings, error) {
	var settings Settings
	var url, secret, updated sql.NullString
	if err := rows.Scan(&settings.UserID, &url, &settings.Email, &settings.SMS, &settings.Webhook, &secret, &updated); err != nil {
		return settings, fmt.Errorf("store: reading the settings: %w", err)
	}
	settings.WebhookURL, settings.WebhookSecret = nullOfString(url), nullOfString(secret)
	made, err := at(updated.String)
	if err != nil {
		return settings, fmt.Errorf("store: the settings' moment: %w", err)
	}
	settings.UpdatedAt = made
	return settings, nil
}
