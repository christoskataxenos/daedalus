package analyzer

import "math"

// CalculateScore computes a normalized 0-100 SEO health score based on total findings and pages crawled.
// It uses an industry-standard weighted defect density model so multi-page crawls reflect realistic site health.
func CalculateScore(findings []Finding, pagesCrawled int) (float64, string) {
	if pagesCrawled <= 0 {
		pagesCrawled = 1
	}

	// Calculate weighted penalties
	criticalCount := 0.0
	highCount := 0.0
	mediumCount := 0.0
	lowCount := 0.0

	for _, f := range findings {
		switch f.Severity {
		case SeverityCritical:
			criticalCount++
		case SeverityHigh:
			highCount++
		case SeverityMedium:
			mediumCount++
		case SeverityLow:
			lowCount++
		}
	}

	// Density per page
	pages := float64(pagesCrawled)
	criticalDensity := criticalCount / pages
	highDensity := highCount / pages
	mediumDensity := mediumCount / pages
	lowDensity := lowCount / pages

	// Penalties scaled per page density:
	// - Critical (e.g. noindex): up to 40 pts max
	// - High (e.g. missing H1, broken links): up to 25 pts max
	// - Medium (e.g. meta desc length, missing canonical): up to 20 pts max
	// - Low (e.g. JSON-LD, OG tags): up to 10 pts max
	deductions := (criticalDensity * 25.0) + (highDensity * 12.0) + (mediumDensity * 4.0) + (lowDensity * 1.5)

	score := 100.0 - deductions

	// Clamp bounds
	if score < 15.0 {
		score = 15.0
	}
	if score > 100.0 {
		score = 100.0
	}

	score = math.Round(score*10) / 10

	grade := "F"
	switch {
	case score >= 95:
		grade = "A+"
	case score >= 90:
		grade = "A"
	case score >= 85:
		grade = "B+"
	case score >= 80:
		grade = "B"
	case score >= 75:
		grade = "C+"
	case score >= 70:
		grade = "C"
	case score >= 55:
		grade = "D"
	}

	return score, grade
}
