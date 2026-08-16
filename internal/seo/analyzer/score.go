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

	// Penalties scaled per page density (standard SEO audit calibration):
	// - Critical (e.g. site down, noindex): 20 pts per occurrence
	// - High (e.g. missing title/H1): 6 pts
	// - Medium (e.g. missing canonical, missing meta desc, thin content): 2.5 pts
	// - Low (e.g. json-ld, alt tag, render-blocking hints): 0.8 pts
	deductions := (criticalDensity * 20.0) + (highDensity * 6.0) + (mediumDensity * 2.5) + (lowDensity * 0.8)

	score := 100.0 - deductions

	// Clamp bounds
	if score < 20.0 {
		score = 20.0
	}
	if score > 100.0 {
		score = 100.0
	}

	score = math.Round(score*10) / 10

	grade := "F"
	switch {
	case score >= 90:
		grade = "A"
	case score >= 80:
		grade = "B"
	case score >= 70:
		grade = "C"
	case score >= 55:
		grade = "D"
	}

	return score, grade
}
