package scanner

import (
	"context"
	"log"
	"net/url"
	"time"

	"github.com/christoskataxenos/daedalus/internal/seo/analyzer"
	"github.com/christoskataxenos/daedalus/internal/seo/crawler"
	"github.com/christoskataxenos/daedalus/internal/seo/db"
)

type Scanner struct {
	db *db.DB
}

func NewScanner(database *db.DB) *Scanner {
	return &Scanner{db: database}
}

func (s *Scanner) RunScan(targetURL string, maxPages int, renderJS bool) (int, error) {
	ctx := context.Background()
	u, err := url.Parse(targetURL)
	if err != nil {
		return 0, err
	}
	
	scanID, err := s.db.CreateScan(ctx, targetURL, u.Host)
	if err != nil {
		return 0, err
	}

	// Run the actual scan asynchronously
	go s.executeScan(scanID, targetURL, maxPages, renderJS)

	return scanID, nil
}

func (s *Scanner) executeScan(scanID int, targetURL string, maxPages int, renderJS bool) {
	ctx := context.Background()

	pages, err := crawler.Crawl(targetURL, maxPages, renderJS)
	if err != nil || len(pages) == 0 {
		log.Println("No usable crawl:", err)
		s.updateFailedScan(ctx, scanID)
		return
	}

	var allFindings []db.Finding
	critical, high, medium, low, info := 0, 0, 0, 0, 0

	for _, page := range pages {
		res := analyzer.AnalyzeOnPage(page)
		res2 := analyzer.AnalyzeTechnical(page)
		res3 := analyzer.AnalyzeStructured(page)
		res4 := analyzer.AnalyzeLinks(page)
		
		findings := append(res.Findings, res2.Findings...)
		findings = append(findings, res3.Findings...)
		findings = append(findings, res4.Findings...)

		for _, f := range findings {
			allFindings = append(allFindings, db.Finding{
				ScanID:    scanID,
				Category:  f.Category,
				CheckID:   f.CheckID,
				Severity:  f.Severity,
				PageURL:   f.PageURL,
				Element:   f.Element,
				Message:   f.Message,
				Suggestion: f.Suggestion,
			})
			
			switch f.Severity {
			case analyzer.SeverityCritical: critical++
			case analyzer.SeverityHigh: high++
			case analyzer.SeverityMedium: medium++
			case analyzer.SeverityLow: low++
			case analyzer.SeverityInfo: info++
			}
		}
	}
	
	var analyzerFindings []analyzer.Finding
	for _, f := range allFindings {
		analyzerFindings = append(analyzerFindings, analyzer.Finding{Severity: f.Severity})
	}
	score, grade := analyzer.CalculateScore(analyzerFindings, len(pages))

	now := time.Now()
	scan := &db.Scan{
		ID:            scanID,
		Status:        "completed",
		Score:         score,
		Grade:         grade,
		PagesCrawled:  len(pages),
		FindingsCount: len(allFindings),
		CriticalCount: critical,
		HighCount:     high,
		MediumCount:   medium,
		LowCount:      low,
		InfoCount:     info,
		CompletedAt:   &now,
	}

	if err := s.db.CompleteScan(ctx, scan, allFindings); err != nil {
		log.Println("Cannot commit scan:", err)
		s.updateFailedScan(ctx, scanID)
	}
}

func (s *Scanner) updateFailedScan(ctx context.Context, scanID int) {
	scan, _ := s.db.GetScan(ctx, scanID)
	if scan != nil {
		scan.Status = "failed"
		now := time.Now()
		scan.CompletedAt = &now
		s.db.UpdateScan(ctx, scan)
	}
}
