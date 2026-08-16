package analyzer

import (
	"bytes"
	"net/url"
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
				Suggestion: "Add descriptive anchor text or alt text for image links. Avoid generic text like \"click here\".",
			})
		}

		if strings.Contains(rel, "nofollow") && strings.HasPrefix(href, "/") {
			findings = append(findings, Finding{
				Category: "links", CheckID: "internal_nofollow", Severity: SeverityLow,
				PageURL: page.URL, Element: href, Message: "Internal link is nofollow",
				Suggestion: "Remove rel=\"nofollow\" from internal links to pass link equity. Use nofollow only for untrusted/external links.",
			})
		}

		// Check for external links without rel attributes
		pageHost := ""
		if pu, err := url.Parse(page.URL); err == nil {
			pageHost = pu.Host
		}
		if strings.HasPrefix(href, "http") && pageHost != "" && rel == "" {
			if lu, err := url.Parse(href); err == nil && lu.Host != "" && lu.Host != pageHost {
				findings = append(findings, Finding{
					Category: "links", CheckID: "external_no_rel", Severity: SeverityLow,
					PageURL: page.URL, Element: href, Message: "External link missing rel attribute",
					Suggestion: "Add rel=\"noopener noreferrer\" to external links for security. Consider nofollow for untrusted links.",
				})
			}
		}
	})

	return CheckResult{Findings: findings}
}
