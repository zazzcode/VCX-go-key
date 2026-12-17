package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// A Report is a row of the reports table: one report built for a user, stored under the run's reports directory.
type Report struct {
	ID         string
	UserID     string
	Kind       string
	StoredName string
	CreatedAt  sql.NullTime
}

// ErrNoReport is answered when the report named is not there.
var ErrNoReport = errors.New("no report of the identifier")

// makeReports makes the reports table when it is not there.
func (s *Store) makeReports(ctx context.Context) error {
	_, err := s.pools.Main.ExecContext(ctx, ""+
		"CREATE TABLE IF NOT EXISTS `reports` ("+
		"`id` varchar(64) NOT NULL,"+
		"`userId` varchar(64) NOT NULL,"+
		"`kind` varchar(16) NOT NULL,"+
		"`storedName` varchar(64) NOT NULL,"+
		"`createdAt` datetime(3) NOT NULL,"+
		"PRIMARY KEY (`id`),"+
		"KEY `the reports of a user` (`userId`)"+
		") ENGINE=InnoDB")
	return err
}

// ReportsOf is the user's reports, newest first.
func (s *Store) ReportsOf(ctx context.Context, userID string) ([]Report, error) {
	rows, err := s.pools.Main.QueryContext(ctx,
		"SELECT id, userId, kind, storedName, createdAt FROM reports WHERE userId = ? ORDER BY createdAt DESC", userID)
	if err != nil {
		return nil, fmt.Errorf("store: reading the reports: %w", err)
	}
	defer rows.Close()
	var reports []Report
	for rows.Next() {
		var report Report
		if err := rows.Scan(&report.ID, &report.UserID, &report.Kind, &report.StoredName, &report.CreatedAt); err != nil {
			return nil, fmt.Errorf("store: reading a report: %w", err)
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the reports: %w", err)
	}
	return reports, nil
}

// ReportByID is the report of the identifier named.
func (s *Store) ReportByID(ctx context.Context, id string) (Report, error) {
	var report Report
	err := s.pools.Main.QueryRowContext(ctx,
		"SELECT id, userId, kind, storedName, createdAt FROM reports WHERE id = ?", id).
		Scan(&report.ID, &report.UserID, &report.Kind, &report.StoredName, &report.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return report, ErrNoReport
	}
	if err != nil {
		return report, fmt.Errorf("store: reading the report: %w", err)
	}
	return report, nil
}

// InsertReport writes the report given, with its identifier made.
func (s *Store) InsertReport(ctx context.Context, report *Report) error {
	report.ID = newID("rep-")
	report.CreatedAt = stamp()
	_, err := s.pools.Main.ExecContext(ctx,
		"INSERT INTO reports (id, userId, kind, storedName, createdAt) VALUES (?, ?, ?, ?, ?)",
		report.ID, report.UserID, report.Kind, report.StoredName, report.CreatedAt)
	if err != nil {
		return fmt.Errorf("store: writing the report: %w", err)
	}
	return nil
}

// LoadReports empties the reports and writes those given. It answers how many rows the table holds after.
func (s *Store) LoadReports(ctx context.Context, reports []Report) (int, error) {
	tx, err := s.pools.Main.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: writing the reports: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM reports"); err != nil {
		return 0, fmt.Errorf("store: emptying the reports: %w", err)
	}
	for _, report := range reports {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO reports (id, userId, kind, storedName, createdAt) VALUES (?, ?, ?, ?, ?)",
			report.ID, report.UserID, report.Kind, report.StoredName, report.CreatedAt); err != nil {
			return 0, fmt.Errorf("store: writing the reports: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: writing the reports: %w", err)
	}
	return len(reports), nil
}
