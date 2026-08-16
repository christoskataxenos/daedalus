package analyzer

import (
	"bytes"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/christoskataxenos/daedalus/internal/seo/crawler"
)

func AnalyzeLinks(page *crawler.CrawledPage) CheckResult {
	var findings []Finding
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(page.HTML))
	if err != nil {
		return CheckResult{}
	}

	if page.StatusCode >= 400 {
		findings = append(findings, Finding{
			Category: "links", CheckID: "broken_link", Severity: SeverityHigh,
			PageURL: page.URL, Message: "Broken link (4xx/5xx status)",
		})
	}

	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		href, _ := s.Attr("href")
		rel, _ := s.Attr("rel")

		if text == "" && s.Find("img").Length() == 0 {
			findings = append(findings, Finding{
				Category: "links", CheckID: "empty_anchor", Severity: SeverityMedium,
				PageURL: page.URL, Element: href, Message: "Empty anchor text",
			})
		}

		if strings.Contains(rel, "nofollow") && strings.HasPrefix(href, "/") {
			findings = append(findings, Finding{
				Category: "links", CheckID: "internal_nofollow", Severity: SeverityLow,
				PageURL: page.URL, Element: href, Message: "Internal link is nofollow",
			})
		}
	})

	return CheckResult{Findings: findings}
}
