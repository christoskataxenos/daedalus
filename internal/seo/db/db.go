package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

type Scan struct {
	ID            int        `json:"id"`
	URL           string     `json:"url"`
	Domain        string     `json:"domain"`
	Status        string     `json:"status"`
	Score         float64    `json:"score"`
	Grade         string     `json:"grade"`
	PagesCrawled  int        `json:"pages_crawled"`
	FindingsCount int        `json:"findings_count"`
	CriticalCount int        `json:"critical_count"`
	HighCount     int        `json:"high_count"`
	MediumCount   int        `json:"medium_count"`
	LowCount      int        `json:"low_count"`
	InfoCount     int        `json:"info_count"`
	StartedAt     time.Time  `json:"started_at"`
	CompletedAt   *time.Time `json:"completed_at"`
	RawData       string     `json:"raw_data"`
}

type Finding struct {
	ID         int       `json:"id"`
	ScanID     int       `json:"scan_id"`
	Category   string    `json:"category"`
	CheckID    string    `json:"check_id"`
	Severity   string    `json:"severity"`
	PageURL    string    `json:"page_url"`
	Element    string    `json:"element"`
	Message    string    `json:"message"`
	Suggestion string    `json:"suggestion"`
	CreatedAt  time.Time `json:"created_at"`
}

func Init(dbPath string) (*DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS scans (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT NOT NULL,
		domain TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'running',
		score REAL,
		grade TEXT,
		pages_crawled INTEGER DEFAULT 0,
		findings_count INTEGER DEFAULT 0,
		critical_count INTEGER DEFAULT 0,
		high_count INTEGER DEFAULT 0,
		medium_count INTEGER DEFAULT 0,
		low_count INTEGER DEFAULT 0,
		info_count INTEGER DEFAULT 0,
		started_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		completed_at DATETIME,
		raw_data TEXT
	);

	CREATE TABLE IF NOT EXISTS findings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		scan_id INTEGER NOT NULL REFERENCES scans(id) ON DELETE CASCADE,
		category TEXT NOT NULL,
		check_id TEXT NOT NULL,
		severity TEXT NOT NULL,
		page_url TEXT,
		element TEXT,
		message TEXT NOT NULL,
		suggestion TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS comparisons (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		scan_a_id INTEGER NOT NULL REFERENCES scans(id),
		scan_b_id INTEGER NOT NULL REFERENCES scans(id),
		diff_data TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ai_explanations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		check_id TEXT NOT NULL,
		severity TEXT NOT NULL,
		context TEXT,
		explanation TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	return &DB{db}, nil
}

func (db *DB) CreateScan(ctx context.Context, url, domain string) (int, error) {
	query := `INSERT INTO scans (url, domain) VALUES (?, ?)`
	res, err := db.ExecContext(ctx, query, url, domain)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

type scanWriter interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func (db *DB) UpdateScan(ctx context.Context, scan *Scan) error {
	return updateScan(ctx, db, scan)
}

func updateScan(ctx context.Context, db scanWriter, scan *Scan) error {
	query := `
	UPDATE scans 
	SET status=?, score=?, grade=?, pages_crawled=?, findings_count=?, 
	    critical_count=?, high_count=?, medium_count=?, low_count=?, info_count=?,
	    completed_at=?, raw_data=?
	WHERE id=? AND status='running'`
	result, err := db.ExecContext(ctx, query,
		scan.Status, scan.Score, scan.Grade, scan.PagesCrawled, scan.FindingsCount,
		scan.CriticalCount, scan.HighCount, scan.MediumCount, scan.LowCount, scan.InfoCount,
		scan.CompletedAt, scan.RawData, scan.ID,
	)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return sql.ErrNoRows
	}
	return err
}

func (db *DB) GetScan(ctx context.Context, id int) (*Scan, error) {
	query := `SELECT id, url, domain, status, COALESCE(score, 0), COALESCE(grade, ''), pages_crawled, findings_count, critical_count, high_count, medium_count, low_count, info_count, started_at, completed_at, COALESCE(raw_data, '') FROM scans WHERE id = ?`
	row := db.QueryRowContext(ctx, query, id)

	var s Scan
	var completedAt sql.NullTime
	err := row.Scan(&s.ID, &s.URL, &s.Domain, &s.Status, &s.Score, &s.Grade, &s.PagesCrawled, &s.FindingsCount, &s.CriticalCount, &s.HighCount, &s.MediumCount, &s.LowCount, &s.InfoCount, &s.StartedAt, &completedAt, &s.RawData)
	if err != nil {
		return nil, err
	}
	if completedAt.Valid {
		s.CompletedAt = &completedAt.Time
	}
	return &s, nil
}

func (db *DB) CompleteScan(ctx context.Context, scan *Scan, findings []Finding) error {
	if scan.Status != "completed" || scan.PagesCrawled < 1 || scan.FindingsCount != len(findings) {
		return fmt.Errorf("inconsistent scan summary")
	}
	for _, finding := range findings {
		if finding.ScanID != scan.ID {
			return fmt.Errorf("finding belongs to another scan")
		}
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO findings (scan_id, category, check_id, severity, page_url, element, message, suggestion) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, f := range findings {
		_, err := stmt.ExecContext(ctx, f.ScanID, f.Category, f.CheckID, f.Severity, f.PageURL, f.Element, f.Message, f.Suggestion)
		if err != nil {
			return err
		}
	}

	if err := updateScan(ctx, tx, scan); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) GetFindingsByScanID(ctx context.Context, scanID int) ([]Finding, error) {
	query := `SELECT id, scan_id, category, check_id, severity, COALESCE(page_url, ''), COALESCE(element, ''), message, COALESCE(suggestion, ''), created_at FROM findings WHERE scan_id = ?`
	rows, err := db.QueryContext(ctx, query, scanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	findings := []Finding{}
	for rows.Next() {
		var f Finding
		err := rows.Scan(&f.ID, &f.ScanID, &f.Category, &f.CheckID, &f.Severity, &f.PageURL, &f.Element, &f.Message, &f.Suggestion, &f.CreatedAt)
		if err != nil {
			return nil, err
		}
		findings = append(findings, f)
	}
	return findings, nil
}

func (db *DB) GetScans(ctx context.Context) ([]Scan, error) {
	query := `SELECT id, url, domain, status, COALESCE(score, 0), COALESCE(grade, ''), pages_crawled, findings_count, critical_count, high_count, medium_count, low_count, info_count, started_at, completed_at FROM scans ORDER BY started_at DESC`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	scans := []Scan{}
	for rows.Next() {
		var s Scan
		var completedAt sql.NullTime
		err := rows.Scan(&s.ID, &s.URL, &s.Domain, &s.Status, &s.Score, &s.Grade, &s.PagesCrawled, &s.FindingsCount, &s.CriticalCount, &s.HighCount, &s.MediumCount, &s.LowCount, &s.InfoCount, &s.StartedAt, &completedAt)
		if err != nil {
			return nil, err
		}
		if completedAt.Valid {
			s.CompletedAt = &completedAt.Time
		}
		scans = append(scans, s)
	}
	return scans, nil
}

func (db *DB) DeleteScan(ctx context.Context, id int) error {
	_, err := db.ExecContext(ctx, `DELETE FROM scans WHERE id = ?`, id)
	return err
}
