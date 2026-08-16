package analyzer

import (
	"bytes"
	"strconv"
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
			Suggestion: "Migrate to HTTPS with valid SSL certificate. Update all internal links and set up HSTS.",
		})
	}

	if len(page.RedirectChain) > 1 {
		findings = append(findings, Finding{
			Category: "technical", CheckID: "redirect_chain", Severity: SeverityMedium,
			PageURL: page.URL, Message: "Redirect chain detected",
			Suggestion: "Eliminate redirect chains. Point links directly to final destination URL.",
		})
	}

	if page.ResponseTime.Seconds() > 2 {
		findings = append(findings, Finding{
			Category: "technical", CheckID: "slow_response", Severity: SeverityMedium,
			PageURL: page.URL, Message: "Slow response time (> 2s)",
			Suggestion: "Optimize server response time. Enable caching, upgrade hosting, optimize database queries.",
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
				Suggestion: "Add <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"> for mobile responsiveness.",
			})
		}

		// Performance checks
		// Check for large images
		doc.Find("img").Each(func(i int, s *goquery.Selection) {
			src, _ := s.Attr("src")
			if strings.HasPrefix(src, "data:") {
				return // skip data URIs
			}
			width, _ := s.Attr("width")
			height, _ := s.Attr("height")
			if width != "" && height != "" {
				w, _ := strconv.Atoi(width)
				h, _ := strconv.Atoi(height)
				if w > 1200 || h > 1200 {
					findings = append(findings, Finding{
						Category: "performance", CheckID: "large_image_dimensions", Severity: SeverityLow,
						PageURL: page.URL, Element: src, Message: "Large image dimensions detected",
						Suggestion: "Resize images to actual display dimensions. Serve responsive images with srcset.",
					})
				}
			}
		})

		// Check page weight
		htmlSize := len(page.HTML)
		if htmlSize > 500*1024 { // > 500KB
			findings = append(findings, Finding{
				Category: "performance", CheckID: "large_html_size", Severity: SeverityMedium,
				PageURL: page.URL, Message: "Large HTML page size (> 500KB)",
				Suggestion: "Minify HTML, remove inline scripts/styles, enable compression (gzip/brotli).",
			})
		}

		// Check for render-blocking resources
		doc.Find("link[rel='stylesheet']").Each(func(i int, s *goquery.Selection) {
			href, _ := s.Attr("href")
			media, _ := s.Attr("media")
			if media == "" || media == "all" || media == "screen" {
				findings = append(findings, Finding{
					Category: "performance", CheckID: "render_blocking_css", Severity: SeverityLow,
					PageURL: page.URL, Element: href, Message: "Render-blocking CSS detected",
					Suggestion: "Defer non-critical CSS or inline critical CSS. Use media attributes for print/mobile-specific stylesheets.",
				})
			}
		})

		// Check for render-blocking scripts in <head>
		var renderBlockingScripts []string
		doc.Find("head script[src]").Each(func(i int, s *goquery.Selection) {
			src, _ := s.Attr("src")
			deferAttr, _ := s.Attr("defer")
			asyncAttr, _ := s.Attr("async")
			scriptType, _ := s.Attr("type")
			// type="module" is deferred by default in modern browsers
			if deferAttr == "" && asyncAttr == "" && scriptType != "module" {
				renderBlockingScripts = append(renderBlockingScripts, src)
			}
		})
		if len(renderBlockingScripts) > 0 {
			findings = append(findings, Finding{
				Category: "performance", CheckID: "render_blocking_js", Severity: SeverityLow,
				PageURL: page.URL, Element: strings.Join(renderBlockingScripts, ", "), Message: "Render-blocking JavaScript in <head>",
				Suggestion: "Add defer, async, or type=\"module\" to scripts in <head>, or move them to the end of <body>.",
			})
		}

		// Content Quality checks
		// Check word count
		bodyText := doc.Find("body").Text()
		words := len(strings.Fields(bodyText))
		if words < 300 {
			findings = append(findings, Finding{
				Category: "content", CheckID: "thin_content", Severity: SeverityMedium,
				PageURL: page.URL, Message: "Thin content detected (< 300 words)",
				Suggestion: "Expand content with comprehensive coverage of topic. Target 1000+ words for competitive keywords.",
			})
		}

		// Check heading structure
		h2s := doc.Find("h2")
		if h2s.Length() == 0 && words > 500 {
			findings = append(findings, Finding{
				Category: "content", CheckID: "missing_subheadings", Severity: SeverityLow,
				PageURL: page.URL, Message: "Missing H2 subheadings for long content",
				Suggestion: "Add H2-H6 subheadings to structure content and improve readability.",
			})
		}

		// Check for keyword in first 100 words
		first100Words := strings.Join(strings.Fields(bodyText)[:min(100, words)], " ")
		title := doc.Find("title").Text()
		if title != "" && !strings.Contains(strings.ToLower(first100Words), strings.ToLower(strings.Fields(title)[0])) {
			findings = append(findings, Finding{
				Category: "content", CheckID: "keyword_not_early", Severity: SeverityLow,
				PageURL: page.URL, Message: "Primary keyword not in first 100 words",
				Suggestion: "Include primary keyword in the first paragraph to signal relevance to search engines.",
			})
		}

		// Accessibility checks
		// Check for lang attribute
		lang, exists := doc.Find("html").Attr("lang")
		if !exists || lang == "" {
			findings = append(findings, Finding{
				Category: "accessibility", CheckID: "missing_lang", Severity: SeverityMedium,
				PageURL: page.URL, Message: "Missing HTML lang attribute",
				Suggestion: "Add lang attribute to <html> tag (e.g., <html lang=\"en\">).",
			})
		}

		// Check for form labels
		doc.Find("input[type='text'], input[type='email'], input[type='password'], textarea, select").Each(func(i int, s *goquery.Selection) {
			id, _ := s.Attr("id")
			name, _ := s.Attr("name")
			ariaLabel, _ := s.Attr("aria-label")
			ariaLabelledBy, _ := s.Attr("aria-labelledby")
			hasLabel := id != "" && doc.Find("label[for='" + id + "']").Length() > 0
			if !hasLabel && ariaLabel == "" && ariaLabelledBy == "" {
				findings = append(findings, Finding{
					Category: "accessibility", CheckID: "missing_form_label", Severity: SeverityHigh,
					PageURL: page.URL, Element: name, Message: "Form input missing accessible label",
					Suggestion: "Add <label for=\"ID\">, aria-label, or aria-labelledby to form controls.",
				})
			}
		})

		// Check for color contrast (basic check - look for inline styles with potential issues)
		doc.Find("[style]").Each(func(i int, s *goquery.Selection) {
			style, _ := s.Attr("style")
			if strings.Contains(strings.ToLower(style), "color:") && strings.Contains(strings.ToLower(style), "background:") {
				findings = append(findings, Finding{
					Category: "accessibility", CheckID: "potential_contrast_issue", Severity: SeverityLow,
					PageURL: page.URL, Message: "Potential color contrast issue in inline styles",
					Suggestion: "Verify text/background color contrast meets WCAG AA (4.5:1). Use accessible color palette.",
				})
			}
		})

		// Check for focus indicators
		htmlStr := string(page.HTML)
		if !strings.Contains(htmlStr, ":focus") && !strings.Contains(htmlStr, "outline:") {
			findings = append(findings, Finding{
				Category: "accessibility", CheckID: "missing_focus_indicator", Severity: SeverityMedium,
				PageURL: page.URL, Message: "No visible focus indicator detected",
				Suggestion: "Add visible :focus styles for keyboard navigation. Never remove outline without replacement.",
			})
		}
	}

	return CheckResult{Findings: findings}
}
