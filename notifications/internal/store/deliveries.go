package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// createDeliveries makes the deliveries table when it is not there, as the first lab's entity has it: a delivery is
// one attempt to tell a user's webhook that an alert crossed, whatever the webhook answered.
const createDeliveries = "" +
	"CREATE TABLE IF NOT EXISTS deliveries (" +
	"id INTEGER PRIMARY KEY AUTOINCREMENT," +
	"alertId INTEGER NOT NULL," +
	"userId varchar(26) NOT NULL," +
	"url varchar(2048) NOT NULL," +
	"status varchar(12) NOT NULL," +
	"attempts INTEGER NOT NULL," +
	"lastError varchar(500) NULL," +
	"responseBody text NULL," +
	"createdAt datetime NOT NULL," +
	"deliveredAt datetime NULL)"

// indexDeliveries is the deliveries table's index, made at open: a user's deliveries by the user.
const indexDeliveries = "CREATE INDEX IF NOT EXISTS deliveries_by_user ON deliveries (userId)"

// A Delivery is a row of the deliveries table.
type Delivery struct {
	ID           int64
	AlertID      int64
	UserID       string
	URL          string
	Status       string // "PENDING", "DELIVERED" or "FAILED"
	Attempts     int32
	LastError    sql.NullString
	ResponseBody sql.NullString
	CreatedAt    time.Time
	DeliveredAt  sql.NullTime
}

// makeDeliveries makes the deliveries table and its index when they are not there.
func (s *Store) makeDeliveries(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, createDeliveries); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, indexDeliveries)
	return err
}

// RecordDelivery writes one attempt of a delivery and answers it with its identifier.
func (s *Store) RecordDelivery(ctx context.Context, delivery Delivery) (Delivery, error) {
	result, err := s.db.ExecContext(ctx,
		"INSERT INTO deliveries (alertId, userId, url, status, attempts, lastError, responseBody, createdAt, deliveredAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		delivery.AlertID, delivery.UserID, delivery.URL, delivery.Status, delivery.Attempts, nullString(delivery.LastError),
		nullString(delivery.ResponseBody), moment(delivery.CreatedAt), nullMoment(delivery.DeliveredAt))
	if err != nil {
		return Delivery{}, fmt.Errorf("store: writing a delivery: %w", err)
	}
	delivery.ID, err = result.LastInsertId()
	if err != nil {
		return Delivery{}, fmt.Errorf("store: a delivery's identifier: %w", err)
	}
	return delivery, nil
}

// DeliveriesOfUser is a page of one user's deliveries by identifier: at most limit of them from the offset-th, and
// the first fifty when the limit is zero.
func (s *Store) DeliveriesOfUser(ctx context.Context, userID string, limit, offset int32) ([]Delivery, error) {
	if limit == 0 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, alertId, userId, url, status, attempts, lastError, responseBody, createdAt, deliveredAt FROM deliveries WHERE userId = ? ORDER BY id DESC LIMIT ? OFFSET ?",
		userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("store: reading the deliveries: %w", err)
	}
	defer rows.Close()
	var deliveries []Delivery
	for rows.Next() {
		delivery, err := scanDelivery(rows)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, delivery)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the deliveries: %w", err)
	}
	return deliveries, nil
}

// LoadDeliveries empties the deliveries table. The fake data holds none, and every start and every reset empties it.
func (s *Store) LoadDeliveries(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM deliveries"); err != nil {
		return fmt.Errorf("store: emptying the deliveries: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM sqlite_sequence WHERE name = 'deliveries'"); err != nil {
		return fmt.Errorf("store: the counter of identifiers: %w", err)
	}
	return nil
}

// scanDelivery is one row as a delivery. The moments are read as they were written.
func scanDelivery(rows *sql.Rows) (Delivery, error) {
	var delivery Delivery
	var last, response, created, delivered sql.NullString
	if err := rows.Scan(&delivery.ID, &delivery.AlertID, &delivery.UserID, &delivery.URL, &delivery.Status,
		&delivery.Attempts, &last, &response, &created, &delivered); err != nil {
		return delivery, fmt.Errorf("store: reading a delivery: %w", err)
	}
	delivery.LastError, delivery.ResponseBody = nullOfString(last), nullOfString(response)
	made, err := at(created.String)
	if err != nil {
		return delivery, fmt.Errorf("store: a delivery's moment: %w", err)
	}
	delivery.CreatedAt = made
	if delivered.Valid {
		moment, err := at(delivered.String)
		if err != nil {
			return delivery, fmt.Errorf("store: a delivery's taking: %w", err)
		}
		delivery.DeliveredAt = sql.NullTime{Time: moment, Valid: true}
	}
	return delivery, nil
}
