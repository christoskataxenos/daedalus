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
			Suggestion: "Add <meta property=\"og:title\" content=\"Page Title\"> for social sharing.",
		})
	}

	twitterCard, _ := doc.Find("meta[name='twitter:card']").Attr("content")
	if twitterCard == "" {
		findings = append(findings, Finding{
			Category: "structured", CheckID: "missing_twitter_card", Severity: SeverityLow,
			PageURL: page.URL, Message: "Missing Twitter Card meta tag",
			Suggestion: "Add <meta name=\"twitter:card\" content=\"summary_large_image\"> for Twitter card display.",
		})
	}

	jsonLD := doc.Find("script[type='application/ld+json']").Text()
	if jsonLD != "" {
		var dummy map[string]interface{}
		if err := json.Unmarshal([]byte(jsonLD), &dummy); err != nil {
			findings = append(findings, Finding{
				Category: "structured", CheckID: "invalid_json_ld", Severity: SeverityMedium,
				PageURL: page.URL, Message: "Invalid JSON-LD syntax",
				Suggestion: "Fix JSON-LD syntax errors. Validate with Google Rich Results Test.",
			})
		}
	} else {
		findings = append(findings, Finding{
			Category: "structured", CheckID: "missing_json_ld", Severity: SeverityLow,
			PageURL: page.URL, Message: "No JSON-LD structured data found",
			Suggestion: "Add JSON-LD structured data (Schema.org) for rich snippets. Start with WebPage, Article, or Product schema.",
		})
	}

	// Check for other Open Graph tags
	ogDesc, _ := doc.Find("meta[property='og:description']").Attr("content")
	if ogDesc == "" {
		findings = append(findings, Finding{
			Category: "structured", CheckID: "missing_og_description", Severity: SeverityLow,
			PageURL: page.URL, Message: "Missing Open Graph description",
			Suggestion: "Add <meta property=\"og:description\" content=\"...\"> for social sharing previews.",
		})
	}

	ogImage, _ := doc.Find("meta[property='og:image']").Attr("content")
	if ogImage == "" {
		findings = append(findings, Finding{
			Category: "structured", CheckID: "missing_og_image", Severity: SeverityLow,
			PageURL: page.URL, Message: "Missing Open Graph image",
			Suggestion: "Add <meta property=\"og:image\" content=\"IMAGE_URL\"> (1200x630px recommended) for social previews.",
		})
	}

	return CheckResult{Findings: findings}
}
