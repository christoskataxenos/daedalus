package analyzer

import "github.com/christoskataxenos/daedalus/internal/seo/crawler"

const (
	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"
	SeverityInfo     = "info"
)

type Finding struct {
	Category   string
	CheckID    string
	Severity   string
	PageURL    string
	Element    string
	Message    string
	Suggestion string
}

type CheckResult struct {
	Findings []Finding
}

type AnalysisResult struct {
	Findings []Finding
}

type Analyzer func(page *crawler.CrawledPage) CheckResult
