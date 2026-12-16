package db

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/christoskataxenos/daedalus/internal/security/models"
)

func TestReportCommitAndRollback(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "reports.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TRIGGER reject_fixture BEFORE INSERT ON findings WHEN NEW.rule_id='bad' BEGIN SELECT RAISE(ABORT, 'fixture'); END"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	scan := &models.Scan{StartedAt: now, CompletedAt: &now, Status: "failed", FindingsCount: 2}
	rows := []models.Finding{{RuleID: "first"}, {RuleID: "bad"}}
	if err := db.SaveReport(scan, rows); err == nil || scan.ID != 0 || rows[0].ScanID != 0 {
		t.Fatal("failed report was published")
	}
	var count int
	if err := db.QueryRow("SELECT (SELECT count(*) FROM scans)+(SELECT count(*) FROM findings)").Scan(&count); err != nil || count != 0 {
		t.Fatalf("rollback: %d %v", count, err)
	}
	rows[1].RuleID = "second"
	if err := db.SaveReport(scan, rows); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT count(*) FROM findings WHERE scan_id=?", scan.ID).Scan(&count); err != nil || count != 2 {
		t.Fatalf("commit: %d %v", count, err)
	}
}
