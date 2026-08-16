package analyzer

import (
	"bytes"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/christoskataxenos/daedalus/internal/seo/crawler"
)

func AnalyzeTechnical(page *crawler.CrawledPage) CheckResult {
	var findings []Finding
	
	if !strings.HasPrefix(page.URL, "https://") {
		findings = append(findings, Finding{
			Category: "technical", CheckID: "not_https", Severity: SeverityCritical,
			PageURL: page.URL, Message: "URL is not using HTTPS",
		})
	}

	if len(page.RedirectChain) > 1 {
		findings = append(findings, Finding{
			Category: "technical", CheckID: "redirect_chain", Severity: SeverityMedium,
			PageURL: page.URL, Message: "Redirect chain detected",
		})
	}

	if page.ResponseTime.Seconds() > 2 {
		findings = append(findings, Finding{
			Category: "technical", CheckID: "slow_response", Severity: SeverityMedium,
			PageURL: page.URL, Message: "Slow response time (> 2s)",
		})
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(page.HTML))
	if err == nil {
		doc.Find("script[src], link[href], img[src]").Each(func(i int, s *goquery.Selection) {
			src, _ := s.Attr("src")
			href, _ := s.Attr("href")
			if strings.HasPrefix(src, "http://") || strings.HasPrefix(href, "http://") {
				findings = append(findings, Finding{
					Category: "technical", CheckID: "mixed_content", Severity: SeverityHigh,
					PageURL: page.URL, Message: "Mixed content (HTTP resource on HTTPS page)",
				})
			}
		})

		viewport, exists := doc.Find("meta[name='viewport']").Attr("content")
		if !exists || viewport == "" {
			findings = append(findings, Finding{
				Category: "technical", CheckID: "missing_viewport", Severity: SeverityHigh,
				PageURL: page.URL, Message: "Missing mobile viewport meta tag",
			})
		}
	}

	return CheckResult{Findings: findings}
}
