package analyzer

import (
	"bytes"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/christoskataxenos/daedalus/internal/seo/crawler"
)

func AnalyzeOnPage(page *crawler.CrawledPage) CheckResult {
	var findings []Finding
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(page.HTML))
	if err != nil {
		return CheckResult{}
	}

	// 1. Title tag
	title := doc.Find("title").Text()
	if title == "" {
		findings = append(findings, Finding{
			Category: "onpage", CheckID: "missing_title", Severity: SeverityHigh,
			PageURL: page.URL, Message: "Missing title tag",
		})
	} else if len(title) < 40 || len(title) > 60 {
		findings = append(findings, Finding{
			Category: "onpage", CheckID: "title_length", Severity: SeverityMedium,
			PageURL: page.URL, Message: "Title length is not optimal (40-60 chars)",
		})
	}

	// 2. Meta description
	desc, exists := doc.Find("meta[name='description']").Attr("content")
	if !exists || desc == "" {
		findings = append(findings, Finding{
			Category: "onpage", CheckID: "missing_meta_desc", Severity: SeverityHigh,
			PageURL: page.URL, Message: "Missing meta description",
		})
	} else if len(desc) < 120 || len(desc) > 160 {
		findings = append(findings, Finding{
			Category: "onpage", CheckID: "meta_desc_length", Severity: SeverityMedium,
			PageURL: page.URL, Message: "Meta description length not optimal (120-160 chars)",
		})
	}

	// 3. H1 tag
	h1s := doc.Find("h1")
	if h1s.Length() == 0 {
		findings = append(findings, Finding{
			Category: "onpage", CheckID: "missing_h1", Severity: SeverityHigh,
			PageURL: page.URL, Message: "Missing H1 tag",
		})
	} else if h1s.Length() > 1 {
		findings = append(findings, Finding{
			Category: "onpage", CheckID: "multiple_h1", Severity: SeverityMedium,
			PageURL: page.URL, Message: "Multiple H1 tags found",
		})
	}

	// 4. Image alt text
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		alt, exists := s.Attr("alt")
		if !exists || strings.TrimSpace(alt) == "" {
			src, _ := s.Attr("src")
			findings = append(findings, Finding{
				Category: "onpage", CheckID: "missing_alt", Severity: SeverityMedium,
				PageURL: page.URL, Element: src, Message: "Image missing alt attribute",
			})
		}
	})

	// Canonical
	canonical, exists := doc.Find("link[rel='canonical']").Attr("href")
	if !exists || canonical == "" {
		findings = append(findings, Finding{
			Category: "onpage", CheckID: "missing_canonical", Severity: SeverityMedium,
			PageURL: page.URL, Message: "Missing canonical tag",
		})
	}

	// Meta robots
	robots, exists := doc.Find("meta[name='robots']").Attr("content")
	if exists && (strings.Contains(strings.ToLower(robots), "noindex") || strings.Contains(strings.ToLower(robots), "nofollow")) {
		findings = append(findings, Finding{
			Category: "onpage", CheckID: "noindex_nofollow", Severity: SeverityCritical,
			PageURL: page.URL, Message: "Page is blocked by meta robots (noindex/nofollow)",
		})
	}

	return CheckResult{Findings: findings}
}
