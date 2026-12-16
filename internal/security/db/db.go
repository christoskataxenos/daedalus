package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/christoskataxenos/daedalus/internal/security/models"
	_ "github.com/mattn/go-sqlite3"
)

const schema = `
CREATE TABLE IF NOT EXISTS scans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_path TEXT NOT NULL,
    scan_type TEXT NOT NULL,
    tool_name TEXT NOT NULL,
    status TEXT NOT NULL,
    findings_count INTEGER DEFAULT 0,
    critical_count INTEGER DEFAULT 0,
    high_count INTEGER DEFAULT 0,
    medium_count INTEGER DEFAULT 0,
    low_count INTEGER DEFAULT 0,
    started_at DATETIME NOT NULL,
    completed_at DATETIME,
    raw_output_path TEXT
);

CREATE TABLE IF NOT EXISTS findings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    scan_id INTEGER NOT NULL,
    rule_id TEXT NOT NULL,
    severity TEXT NOT NULL,
    file_path TEXT,
    line_start INTEGER,
    line_end INTEGER,
    message TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (scan_id) REFERENCES scans(id)
);

CREATE TABLE IF NOT EXISTS controls (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    applicable BOOLEAN DEFAULT 1,
    justification TEXT,
    implementation_status TEXT,
    evidence_path TEXT,
    last_reviewed DATETIME
);

CREATE TABLE IF NOT EXISTS projects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT UNIQUE NOT NULL,
    path TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    sentinel_config_path TEXT
);

CREATE TABLE IF NOT EXISTS pipeline_runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER NOT NULL,
    github_run_id INTEGER,
    branch TEXT,
    status TEXT,
    started_at DATETIME,
    completed_at DATETIME,
    FOREIGN KEY (project_id) REFERENCES projects(id)
);

CREATE INDEX IF NOT EXISTS idx_scans_project ON scans(project_path);
CREATE INDEX IF NOT EXISTS idx_scans_type ON scans(scan_type);
CREATE INDEX IF NOT EXISTS idx_findings_scan ON findings(scan_id);
CREATE INDEX IF NOT EXISTS idx_controls_category ON controls(category);
`

type DB struct {
	*sql.DB
	path string
}

func Open(dbPath string) (*DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	sqlDB, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db := &DB{DB: sqlDB, path: dbPath}
	if err := db.init(); err != nil {
		return nil, err
	}
	return db, nil
}

func (db *DB) init() error {
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("init schema: %w", err)
	}

	// Seed controls if empty
	count := 0
	db.QueryRow("SELECT COUNT(*) FROM controls").Scan(&count)
	if count == 0 {
		return db.seedControls()
	}
	return nil
}

func (db *DB) seedControls() error {
	controls := []models.Control{
		// A.5 Organizational
		{ID: "A.5.1", Name: "Policies for information security", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.2", Name: "Information security roles and responsibilities", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.3", Name: "Segregation of duties", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.4", Name: "Management responsibilities", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.7", Name: "Threat intelligence", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.8", Name: "Information security in project management", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.9", Name: "Inventory of assets", Category: "organizational", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.5.10", Name: "Acceptable use of assets", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.12", Name: "Classification of information", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.13", Name: "Labelling of information", Category: "organizational", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.5.14", Name: "Information transfer", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.15", Name: "Access control", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.16", Name: "Identity management", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.17", Name: "Authentication information", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.18", Name: "Access rights", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.24", Name: "Information security incident management", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.25", Name: "Assessment of information security events", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.26", Name: "Response to information security incidents", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.27", Name: "Learning from information security incidents", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.28", Name: "Collection of evidence", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.31", Name: "Legal, statutory, regulatory and contractual requirements", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.32", Name: "Intellectual property rights", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.33", Name: "Protection of records", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.34", Name: "Privacy and protection of PII", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.35", Name: "Independent review", Category: "organizational", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.5.36", Name: "Compliance with policies", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.5.37", Name: "Documented operating procedures", Category: "organizational", Applicable: true, ImplementationStatus: "implemented"},

		// A.6 People
		{ID: "A.6.3", Name: "Information security awareness, education and training", Category: "people", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.6.7", Name: "Remote working", Category: "people", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.6.8", Name: "Information security event reporting", Category: "people", Applicable: true, ImplementationStatus: "implemented"},

		// A.7 Physical
		{ID: "A.7.1", Name: "Physical security perimeters", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.2", Name: "Physical entry", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.3", Name: "Securing offices, rooms and facilities", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.4", Name: "Physical security monitoring", Category: "physical", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.7.5", Name: "Protection against physical and environmental threats", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.6", Name: "Working in secure areas", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.7", Name: "Clear desk and clear screen", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.8", Name: "Equipment siting and protection", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.9", Name: "Security of assets off-premises", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.10", Name: "Storage media", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.11", Name: "Supporting utilities", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.12", Name: "Cabling security", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.13", Name: "Equipment maintenance", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.7.14", Name: "Secure disposal or re-use of equipment", Category: "physical", Applicable: true, ImplementationStatus: "implemented"},

		// A.8 Technological
		{ID: "A.8.1", Name: "User endpoint devices", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.2", Name: "Privileged access rights", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.3", Name: "Information access restriction", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.4", Name: "Access to source code", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.5", Name: "Secure authentication", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.6", Name: "Capacity management", Category: "technological", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.8.7", Name: "Malware protection", Category: "technological", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.8.8", Name: "Technical vulnerability management", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.9", Name: "Configuration management", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.10", Name: "Information deletion", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.11", Name: "Data masking", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.12", Name: "Data leakage prevention", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.13", Name: "Information backup", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.14", Name: "Redundancy", Category: "technological", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.8.15", Name: "Logging", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.16", Name: "Monitoring activities", Category: "technological", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.8.17", Name: "Clock synchronization", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.18", Name: "Privileged utility programs", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.19", Name: "Installation of software on operational systems", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.20", Name: "Network controls", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.21", Name: "Network security", Category: "technological", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.8.22", Name: "Segregation in networks", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.24", Name: "Cryptography", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.25", Name: "Secure development lifecycle", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.26", Name: "Application security requirements", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.27", Name: "Secure system architecture and engineering principles", Category: "technological", Applicable: true, ImplementationStatus: "in_progress"},
		{ID: "A.8.28", Name: "Secure coding", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.29", Name: "Security testing in development and acceptance", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.30", Name: "Outsourced development", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.31", Name: "Separation of development, test and production environments", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.32", Name: "Change management", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.33", Name: "Test information", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
		{ID: "A.8.34", Name: "Protection of information during audit testing", Category: "technological", Applicable: true, ImplementationStatus: "implemented"},
	}

	stmt, err := db.Prepare(`
		INSERT INTO controls (id, name, category, applicable, implementation_status)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, c := range controls {
		_, err := stmt.Exec(c.ID, c.Name, c.Category, c.Applicable, c.ImplementationStatus)
		if err != nil {
			return err
		}
	}
	return nil
}

// Scan operations
func (db *DB) CreateScan(scan *models.Scan) (int64, error) {
	return insertScan(db, scan)
}

func insertScan(db statementWriter, scan *models.Scan) (int64, error) {
	res, err := db.Exec(`
		INSERT INTO scans (project_path, scan_type, tool_name, status, findings_count, critical_count, high_count, medium_count, low_count, started_at, raw_output_path)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, scan.ProjectPath, scan.ScanType, scan.ToolName, scan.Status,
		scan.FindingsCount, scan.CriticalCount, scan.HighCount, scan.MediumCount, scan.LowCount,
		scan.StartedAt, scan.RawOutputPath)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) UpdateScan(scan *models.Scan) error {
	_, err := db.Exec(`
		UPDATE scans SET status=?, findings_count=?, critical_count=?, high_count=?, medium_count=?, low_count=?, completed_at=?
		WHERE id=?
	`, scan.Status, scan.FindingsCount, scan.CriticalCount, scan.HighCount, scan.MediumCount, scan.LowCount, scan.CompletedAt, scan.ID)
	return err
}

func (db *DB) GetScans(projectPath string, limit int) ([]models.Scan, error) {
	query := `SELECT id, project_path, scan_type, tool_name, status, findings_count, critical_count, high_count, medium_count, low_count, started_at, completed_at, raw_output_path FROM scans`
	var args []interface{}
	if projectPath != "" && projectPath != "all" {
		query += " WHERE project_path=?"
		args = append(args, projectPath)
	}
	query += " ORDER BY started_at DESC"
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scans []models.Scan
	for rows.Next() {
		var s models.Scan
		var completedAt sql.NullTime
		err := rows.Scan(&s.ID, &s.ProjectPath, &s.ScanType, &s.ToolName, &s.Status,
			&s.FindingsCount, &s.CriticalCount, &s.HighCount, &s.MediumCount, &s.LowCount,
			&s.StartedAt, &completedAt, &s.RawOutputPath)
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

func (db *DB) GetScanByID(id int) (*models.Scan, error) {
	var s models.Scan
	var completedAt sql.NullTime
	err := db.QueryRow(`
		SELECT id, project_path, scan_type, tool_name, status, findings_count, critical_count, high_count, medium_count, low_count, started_at, completed_at, raw_output_path
		FROM scans WHERE id=?
	`, id).Scan(&s.ID, &s.ProjectPath, &s.ScanType, &s.ToolName, &s.Status,
		&s.FindingsCount, &s.CriticalCount, &s.HighCount, &s.MediumCount, &s.LowCount,
		&s.StartedAt, &completedAt, &s.RawOutputPath)
	if err != nil {
		return nil, err
	}
	if completedAt.Valid {
		s.CompletedAt = &completedAt.Time
	}
	return &s, nil
}

func (db *DB) DeleteScan(id int) error {
	_, err := db.Exec("DELETE FROM findings WHERE scan_id=?", id)
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM scans WHERE id=?", id)
	return err
}

func (db *DB) ClearAllScans() error {
	_, err := db.Exec("DELETE FROM findings")
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM scans")
	return err
}

// Finding operations
func (db *DB) CreateFinding(f *models.Finding) (int64, error) {
	return insertFinding(db, f)
}

func insertFinding(db statementWriter, f *models.Finding) (int64, error) {
	res, err := db.Exec(`
		INSERT INTO findings (scan_id, rule_id, severity, file_path, line_start, line_end, message)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, f.ScanID, f.RuleID, f.Severity, f.FilePath, f.LineStart, f.LineEnd, f.Message)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) GetFindingsByScanID(scanID int) ([]models.Finding, error) {
	rows, err := db.Query(`
		SELECT id, scan_id, rule_id, severity, file_path, line_start, line_end, message, created_at
		FROM findings WHERE scan_id=?
	`, scanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var findings []models.Finding
	for rows.Next() {
		var f models.Finding
		var createdAt sql.NullTime
		err := rows.Scan(&f.ID, &f.ScanID, &f.RuleID, &f.Severity, &f.FilePath, &f.LineStart, &f.LineEnd, &f.Message, &createdAt)
		if err != nil {
			log.Printf("Error scanning finding row: %v", err)
			continue
		}
		if createdAt.Valid {
			f.CreatedAt = createdAt.Time
		} else {
			f.CreatedAt = time.Now()
		}
		findings = append(findings, f)
	}
	return findings, nil
}

func (db *DB) GetAllFindings(limit int) ([]models.Finding, error) {
	query := `
		SELECT id, scan_id, rule_id, severity, file_path, line_start, line_end, message, created_at
		FROM findings ORDER BY id DESC
	`
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var findings []models.Finding
	for rows.Next() {
		var f models.Finding
		var createdAt sql.NullTime
		err := rows.Scan(&f.ID, &f.ScanID, &f.RuleID, &f.Severity, &f.FilePath, &f.LineStart, &f.LineEnd, &f.Message, &createdAt)
		if err != nil {
			log.Printf("Error scanning all findings row: %v", err)
			continue
		}
		if createdAt.Valid {
			f.CreatedAt = createdAt.Time
		} else {
			f.CreatedAt = time.Now()
		}
		findings = append(findings, f)
	}
	return findings, nil
}

// Control operations
func (db *DB) GetControls(category string) ([]models.Control, error) {
	query := `SELECT id, name, category, applicable, justification, implementation_status, evidence_path, last_reviewed FROM controls`
	args := []interface{}{}
	if category != "" {
		query += " WHERE category=?"
		args = append(args, category)
	}
	query += " ORDER BY id"

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var controls []models.Control
	for rows.Next() {
		var c models.Control
		var lastReviewed sql.NullTime
		var justification, evidencePath sql.NullString
		err := rows.Scan(&c.ID, &c.Name, &c.Category, &c.Applicable, &justification, &c.ImplementationStatus, &evidencePath, &lastReviewed)
		if err != nil {
			return nil, err
		}
		if justification.Valid {
			c.Justification = &justification.String
		}
		if evidencePath.Valid {
			c.EvidencePath = &evidencePath.String
		}
		if lastReviewed.Valid {
			c.LastReviewed = &lastReviewed.Time
		}
		controls = append(controls, c)
	}
	return controls, nil
}

func (db *DB) GetControlByID(id string) (*models.Control, error) {
	var c models.Control
	var lastReviewed sql.NullTime
	var justification, evidencePath sql.NullString
	err := db.QueryRow(`
		SELECT id, name, category, applicable, justification, implementation_status, evidence_path, last_reviewed
		FROM controls WHERE id=?
	`, id).Scan(&c.ID, &c.Name, &c.Category, &c.Applicable, &justification, &c.ImplementationStatus, &evidencePath, &lastReviewed)
	if err != nil {
		return nil, err
	}
	if justification.Valid {
		c.Justification = &justification.String
	}
	if evidencePath.Valid {
		c.EvidencePath = &evidencePath.String
	}
	if lastReviewed.Valid {
		c.LastReviewed = &lastReviewed.Time
	}
	return &c, nil
}

func (db *DB) UpdateControlStatus(id, status string) error {
	now := time.Now()
	_, err := db.Exec(`UPDATE controls SET implementation_status=?, last_reviewed=? WHERE id=?`, status, now, id)
	return err
}

func (db *DB) GetComplianceScore() (*models.ComplianceScore, error) {
	var score models.ComplianceScore
	err := db.QueryRow(`
		SELECT 
			COUNT(*) as total,
			SUM(CASE WHEN applicable THEN 1 ELSE 0 END) as applicable,
			SUM(CASE WHEN applicable AND implementation_status='implemented' THEN 1 ELSE 0 END) as implemented,
			SUM(CASE WHEN applicable AND implementation_status='in_progress' THEN 1 ELSE 0 END) as in_progress,
			SUM(CASE WHEN applicable AND implementation_status='not_started' THEN 1 ELSE 0 END) as not_started,
			SUM(CASE WHEN NOT applicable THEN 1 ELSE 0 END) as not_applicable
		FROM controls
	`).Scan(&score.TotalControls, &score.ApplicableControls, &score.Implemented, &score.InProgress, &score.NotStarted, &score.NotApplicable)
	if err != nil {
		return nil, err
	}
	if score.ApplicableControls > 0 {
		score.Score = float64(score.Implemented) / float64(score.ApplicableControls) * 100
	}
	return &score, nil
}

// Project operations
func (db *DB) CreateProject(p *models.Project) (int64, error) {
	res, err := db.Exec(`INSERT INTO projects (name, path, sentinel_config_path) VALUES (?, ?, ?)`, p.Name, p.Path, p.SentinelConfigPath)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) GetProjects() ([]models.Project, error) {
	rows, err := db.Query(`SELECT id, name, path, created_at, sentinel_config_path FROM projects`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		err := rows.Scan(&p.ID, &p.Name, &p.Path, &p.CreatedAt, &p.SentinelConfigPath)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, nil
}

// Pipeline operations
func (db *DB) CreatePipelineRun(run *models.PipelineRun) (int64, error) {
	res, err := db.Exec(`INSERT INTO pipeline_runs (project_id, github_run_id, branch, status, started_at) VALUES (?, ?, ?, ?, ?)`,
		run.ProjectID, run.GitHubRunID, run.Branch, run.Status, run.StartedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) GetPipelineRuns(projectID int, limit int) ([]models.PipelineRun, error) {
	query := `SELECT id, project_id, github_run_id, branch, status, started_at, completed_at FROM pipeline_runs WHERE project_id=? ORDER BY started_at DESC`
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := db.Query(query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []models.PipelineRun
	for rows.Next() {
		var r models.PipelineRun
		var completedAt sql.NullTime
		err := rows.Scan(&r.ID, &r.ProjectID, &r.GitHubRunID, &r.Branch, &r.Status, &r.StartedAt, &completedAt)
		if err != nil {
			return nil, err
		}
		if completedAt.Valid {
			r.CompletedAt = &completedAt.Time
		}
		runs = append(runs, r)
	}
	return runs, nil
}

func (db *DB) Close() error {
	return db.DB.Close()
}
type statementWriter interface {
	Exec(string, ...any) (sql.Result, error)
}

// SaveReport publishes IDs only after the report and all its rows commit.
func (db *DB) SaveReport(scan *models.Scan, findings []models.Finding) error {
	if scan.FindingsCount != len(findings) {
		return fmt.Errorf("inconsistent finding count")
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	id, err := insertScan(tx, scan)
	if err != nil {
		return err
	}
	for _, finding := range findings {
		finding.ScanID = int(id)
		if _, err := insertFinding(tx, &finding); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("UPDATE scans SET completed_at=? WHERE id=?", scan.CompletedAt, id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	scan.ID = int(id)
	for j := range findings {
		findings[j].ScanID = scan.ID
	}
	return nil
}
