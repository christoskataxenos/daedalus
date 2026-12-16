package orchestrator

import (
	"context"
	"errors"
)

type DualAuditRequest struct {
	ProjectPath string `json:"project_path"`
	TargetURL   string `json:"target_url"`
	MaxPages    int    `json:"max_pages"`
}

type DualAuditResult struct {
	SecurityScore float64 `json:"security_score"`
	SecurityGrade string  `json:"security_grade"`
	SEOScore      float64 `json:"seo_score"`
	SEOGrade      string  `json:"seo_grade"`
	OverallScore  float64 `json:"overall_score"`
	OverallGrade  string  `json:"overall_grade"`
	DikastisScan  any     `json:"dikastis_scan,omitempty"`
	ArachneScan   any     `json:"arachne_scan,omitempty"`
	Error         string  `json:"error,omitempty"`
}

func (s *Supervisor) RunDualAudit(ctx context.Context, req DualAuditRequest) (*DualAuditResult, error) {
	return nil, errors.New("combined scoring unavailable")
}
