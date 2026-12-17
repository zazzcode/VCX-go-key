package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// createAlerts makes the alerts table when it is not there, as the first lab's entity has it: an alert is a user's
// watch on a market, above or below a level, with an optional label, and a smart alert holds the expression it was
// written with instead of the level.
const createAlerts = "" +
	"CREATE TABLE IF NOT EXISTS alerts (" +
	"id INTEGER PRIMARY KEY AUTOINCREMENT," +
	"userId varchar(26) NOT NULL," +
	"symbol varchar(32) NOT NULL," +
	"direction varchar(8) NOT NULL," +
	"threshold varchar(32) NOT NULL," +
	"label varchar(200) NULL," +
	"expression varchar(500) NULL," +
	"enabled boolean NOT NULL," +
	"lastTriggeredAt datetime NULL," +
	"createdAt datetime NOT NULL)"

// indexAlerts are the alerts table's indexes, made at open: a user's alerts by the user, and the enabled alerts the
// evaluation reads.
const indexAlerts = "" +
	"CREATE INDEX IF NOT EXISTS alerts_by_user ON alerts (userId)" +
	";CREATE INDEX IF NOT EXISTS alerts_enabled ON alerts (enabled)"

// ErrNoAlert says an alert the caller named is not there.
var ErrNoAlert = errors.New("store: no such alert")

// An Alert is a row of the alerts table.
type Alert struct {
	ID              int64
	UserID          string
	Symbol          string
	Direction       string // "ABOVE" or "BELOW"
	Threshold       string // a decimal as the API carries it
	Label           sql.NullString
	Expression      sql.NullString // a smart alert's expression, in place of the level
	Enabled         bool
	LastTriggeredAt sql.NullTime
	CreatedAt       time.Time
}

// makeAlerts makes the alerts table and its indexes when they are not there.
func (s *Store) makeAlerts(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, createAlerts); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, indexAlerts)
	return err
}

// CreateAlert writes the caller's alert and answers it with its identifier. The moments are written as the store
// writes them.
func (s *Store) CreateAlert(ctx context.Context, alert Alert) (Alert, error) {
	result, err := s.db.ExecContext(ctx,
		"INSERT INTO alerts (userId, symbol, direction, threshold, label, expression, enabled, lastTriggeredAt, createdAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		alert.UserID, alert.Symbol, alert.Direction, alert.Threshold, nullString(alert.Label), nullString(alert.Expression),
		alert.Enabled, nullMoment(alert.LastTriggeredAt), moment(alert.CreatedAt))
	if err != nil {
		return Alert{}, fmt.Errorf("store: writing an alert: %w", err)
	}
	alert.ID, err = result.LastInsertId()
	if err != nil {
		return Alert{}, fmt.Errorf("store: an alert's identifier: %w", err)
	}
	return alert, nil
}

// AlertByID is one alert by its identifier.
func (s *Store) AlertByID(ctx context.Context, id int64) (Alert, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, userId, symbol, direction, threshold, label, expression, enabled, lastTriggeredAt, createdAt FROM alerts WHERE id = ?", id)
	if err != nil {
		return Alert{}, fmt.Errorf("store: reading an alert: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return Alert{}, fmt.Errorf("%w: %d", ErrNoAlert, id)
	}
	alert, err := scanAlert(rows)
	if err != nil {
		return Alert{}, err
	}
	return alert, rows.Err()
}

// AlertsOfUser is a page of one user's alerts by identifier: at most limit of them from the offset-th, and the first
// fifty when the limit is zero.
func (s *Store) AlertsOfUser(ctx context.Context, userID string, limit, offset int32) ([]Alert, error) {
	if limit == 0 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, userId, symbol, direction, threshold, label, expression, enabled, lastTriggeredAt, createdAt FROM alerts WHERE userId = ? ORDER BY id LIMIT ? OFFSET ?",
		userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("store: reading the alerts: %w", err)
	}
	defer rows.Close()
	return collectAlerts(rows)
}

// EnabledAlerts is every enabled alert, by identifier: what an evaluation crosses.
func (s *Store) EnabledAlerts(ctx context.Context) ([]Alert, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, userId, symbol, direction, threshold, label, expression, enabled, lastTriggeredAt, createdAt FROM alerts WHERE enabled ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("store: reading the enabled alerts: %w", err)
	}
	defer rows.Close()
	return collectAlerts(rows)
}

// DeleteAlert removes one alert of one user and answers it. An alert of another user's is not there.
func (s *Store) DeleteAlert(ctx context.Context, id int64, userID string) (Alert, error) {
	alert, err := s.AlertByID(ctx, id)
	if err != nil {
		return Alert{}, err
	}
	if alert.UserID != userID {
		return Alert{}, fmt.Errorf("%w: %d", ErrNoAlert, id)
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM alerts WHERE id = ?", id); err != nil {
		return Alert{}, fmt.Errorf("store: removing an alert: %w", err)
	}
	return alert, nil
}

// Triggered writes when an alert last fired.
func (s *Store) Triggered(ctx context.Context, id int64, at time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE alerts SET lastTriggeredAt = ? WHERE id = ?", moment(at), id)
	if err != nil {
		return fmt.Errorf("store: writing an alert's firing: %w", err)
	}
	return nil
}

// LoadAlerts empties the alerts table and writes the alerts given, with the identifiers they carry: what every start
// and every reset does, the counter of identifiers brought back with the rows. It answers how many rows the table
// holds after it, in one transaction.
func (s *Store) LoadAlerts(ctx context.Context, alerts []Alert) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: writing the alerts: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM alerts"); err != nil {
		return 0, fmt.Errorf("store: emptying the alerts: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sqlite_sequence WHERE name = 'alerts'"); err != nil {
		return 0, fmt.Errorf("store: the counter of identifiers: %w", err)
	}
	for _, alert := range alerts {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO alerts (id, userId, symbol, direction, threshold, label, expression, enabled, lastTriggeredAt, createdAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			alert.ID, alert.UserID, alert.Symbol, alert.Direction, alert.Threshold, nullString(alert.Label), nullString(alert.Expression),
			alert.Enabled, nullMoment(alert.LastTriggeredAt), moment(alert.CreatedAt)); err != nil {
			return 0, fmt.Errorf("store: writing the alerts: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: writing the alerts: %w", err)
	}
	return len(alerts), nil
}

// collectAlerts reads every row a query of the alerts answered.
func collectAlerts(rows *sql.Rows) ([]Alert, error) {
	var alerts []Alert
	for rows.Next() {
		alert, err := scanAlert(rows)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, alert)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the alerts: %w", err)
	}
	return alerts, nil
}

// scanAlert is one row as an alert. The moments are read as they were written.
func scanAlert(rows *sql.Rows) (Alert, error) {
	var alert Alert
	var label, expression, last, created sql.NullString
	if err := rows.Scan(&alert.ID, &alert.UserID, &alert.Symbol, &alert.Direction, &alert.Threshold,
		&label, &expression, &alert.Enabled, &last, &created); err != nil {
		return alert, fmt.Errorf("store: reading an alert: %w", err)
	}
	alert.Label, alert.Expression = nullOfString(label), nullOfString(expression)
	made, err := at(created.String)
	if err != nil {
		return alert, fmt.Errorf("store: an alert's moment: %w", err)
	}
	alert.CreatedAt = made
	if last.Valid {
		moment, err := at(last.String)
		if err != nil {
			return alert, fmt.Errorf("store: an alert's firing: %w", err)
		}
		alert.LastTriggeredAt = sql.NullTime{Time: moment, Valid: true}
	}
	return alert, nil
}

// nullString is a moment or a string as a column takes it, nil when absent.
func nullMoment(at sql.NullTime) any {
	if at.Valid {
		return moment(at.Time)
	}
	return nil
}

// nullString is a string as a column takes it, nil when absent.
func nullString(value sql.NullString) any {
	if value.Valid {
		return value.String
	}
	return nil
}

// nullOfString is a column's string as the store holds it, absent when the column is null.
func nullOfString(value sql.NullString) sql.NullString {
	if value.Valid {
		return sql.NullString{String: value.String, Valid: true}
	}
	return sql.NullString{}
}
