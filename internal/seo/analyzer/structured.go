package analyzer

import (
	"bytes"
	"encoding/json"

	"github.com/PuerkitoBio/goquery"
	"github.com/christoskataxenos/daedalus/internal/seo/crawler"
)

func AnalyzeStructured(page *crawler.CrawledPage) CheckResult {
	var findings []Finding
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(page.HTML))
	if err != nil {
		return CheckResult{}
	}

	ogTitle, _ := doc.Find("meta[property='og:title']").Attr("content")
	if ogTitle == "" {
		findings = append(findings, Finding{
			Category: "structured", CheckID: "missing_og_title", Severity: SeverityLow,
			PageURL: page.URL, Message: "Missing Open Graph title",
		})
	}

	twitterCard, _ := doc.Find("meta[name='twitter:card']").Attr("content")
	if twitterCard == "" {
		findings = append(findings, Finding{
			Category: "structured", CheckID: "missing_twitter_card", Severity: SeverityLow,
			PageURL: page.URL, Message: "Missing Twitter Card meta tag",
		})
	}

	jsonLD := doc.Find("script[type='application/ld+json']").Text()
	if jsonLD != "" {
		var dummy map[string]interface{}
		if err := json.Unmarshal([]byte(jsonLD), &dummy); err != nil {
			findings = append(findings, Finding{
				Category: "structured", CheckID: "invalid_json_ld", Severity: SeverityMedium,
				PageURL: page.URL, Message: "Invalid JSON-LD syntax",
			})
		}
	} else {
		findings = append(findings, Finding{
			Category: "structured", CheckID: "missing_json_ld", Severity: SeverityLow,
			PageURL: page.URL, Message: "No JSON-LD structured data found",
		})
	}

	return CheckResult{Findings: findings}
}
