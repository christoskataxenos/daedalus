package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestCompletionRollback(t *testing.T) {
	ctx := context.Background()
	db, err := Init(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	id, err := db.CreateScan(ctx, "https://example.invalid", "example.invalid")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TRIGGER reject_update BEFORE UPDATE ON scans BEGIN SELECT RAISE(ABORT, 'fixture'); END"); err != nil {
		t.Fatal(err)
	}
	err = db.CompleteScan(ctx, &Scan{ID: id, Status: "completed", PagesCrawled: 1, FindingsCount: 1}, []Finding{{ScanID: id}})
	if err == nil {
		t.Fatal("expected update failure")
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM findings").Scan(&count); err != nil || count != 0 {
		t.Fatalf("rollback: %d %v", count, err)
	}
}

func TestCompletionIsFinal(t *testing.T) {
	ctx := context.Background()
	db, err := Init(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	id, err := db.CreateScan(ctx, "https://example.invalid", "example.invalid")
	if err != nil {
		t.Fatal(err)
	}
	scan := &Scan{ID: id, Status: "completed", PagesCrawled: 1, FindingsCount: 1}
	if err := db.CompleteScan(ctx, scan, []Finding{{ScanID: id + 1}}); err == nil {
		t.Fatal("foreign finding accepted")
	}
	rows := []Finding{{ScanID: id}}
	if err := db.CompleteScan(ctx, scan, rows); err != nil {
		t.Fatal(err)
	}
	if err := db.CompleteScan(ctx, scan, rows); err == nil {
		t.Fatal("duplicate completion accepted")
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM findings WHERE scan_id=?", id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("findings: %d %v", count, err)
	}
}
