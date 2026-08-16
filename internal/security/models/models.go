package models

import (
	"time"
)

// Scan represents a security scan execution
type Scan struct {
	ID              int       `json:"id"`
	ProjectPath     string    `json:"project_path"`
	ScanType        string    `json:"scan_type"`        // sast, sca, secrets, iac, container
	ToolName        string    `json:"tool_name"`        // semgrep, trivy, gitleaks, checkov
	Status          string    `json:"status"`           // passed, failed, error
	FindingsCount   int       `json:"findings_count"`
	CriticalCount   int       `json:"critical_count"`
	HighCount       int       `json:"high_count"`
	MediumCount     int       `json:"medium_count"`
	LowCount        int       `json:"low_count"`
	StartedAt       time.Time `json:"started_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
	RawOutputPath   string    `json:"raw_output_path"`
}

// Finding represents a single security finding
type Finding struct {
	ID          int       `json:"id"`
	ScanID      int       `json:"scan_id"`
	RuleID      string    `json:"rule_id"`
	Severity    string    `json:"severity"`    // critical, high, medium, low, info
	FilePath    string    `json:"file_path"`
	LineStart   int       `json:"line_start"`
	LineEnd     int       `json:"line_end"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
}

// Control represents an ISO 27001 control
type Control struct {
	ID                   string     `json:"id"`                    // e.g., A.8.4
	Name                 string     `json:"name"`
	Category             string     `json:"category"`             // organizational, people, physical, technological
	Applicable           bool       `json:"applicable"`
	Justification        *string    `json:"justification,omitempty"`
	ImplementationStatus string     `json:"implementation_status"` // not_started, in_progress, implemented, na
	EvidencePath         *string    `json:"evidence_path,omitempty"`
	LastReviewed         *time.Time `json:"last_reviewed,omitempty"`
}

// Project represents a dikastis-managed project
type Project struct {
	ID                 int       `json:"id"`
	Name               string    `json:"name"`
	Path               string    `json:"path"`
	CreatedAt          time.Time `json:"created_at"`
	SentinelConfigPath string    `json:"sentinel_config_path"`
}

// PipelineRun represents a CI/CD pipeline execution
type PipelineRun struct {
	ID            int        `json:"id"`
	ProjectID     int        `json:"project_id"`
	GitHubRunID   int64      `json:"github_run_id"`
	Branch        string     `json:"branch"`
	Status        string     `json:"status"` // success, failure, cancelled
	StartedAt     time.Time  `json:"started_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}

// ComplianceScore represents overall compliance metrics
type ComplianceScore struct {
	TotalControls      int     `json:"total_controls"`
	ApplicableControls int     `json:"applicable_controls"`
	Implemented        int     `json:"implemented"`
	InProgress         int     `json:"in_progress"`
	NotStarted         int     `json:"not_started"`
	NotApplicable      int     `json:"not_applicable"`
	Score              float64 `json:"score"` // percentage
}