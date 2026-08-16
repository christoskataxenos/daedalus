package crawler

import (
	"net/url"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

type CrawledPage struct {
	URL           string
	StatusCode    int
	HTML          []byte
	Headers       map[string]string
	ResponseTime  time.Duration
	Links         []string
	RedirectChain []string
}

func Crawl(seedURL string, maxPages int, renderJS bool) ([]*CrawledPage, error) {
	u, err := url.Parse(seedURL)
	if err != nil {
		return nil, err
	}
	domain := u.Host
	apexDomain := strings.TrimPrefix(domain, "www.")
	wwwDomain := "www." + apexDomain

	c := colly.NewCollector(
		colly.AllowedDomains(domain, apexDomain, wwwDomain),
		colly.MaxDepth(3),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 (compatible; ArachneSEO/1.0; +https://github.com/christoskataxenos/arachne)"),
		colly.IgnoreRobotsTxt(),
	)
	c.SetRequestTimeout(10 * time.Second)
	
	if maxPages <= 0 {
		maxPages = 50
	}
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		RandomDelay: 100 * time.Millisecond,
		Delay:       100 * time.Millisecond,
	})

	var pages []*CrawledPage
	visited := make(map[string]bool)

	c.OnResponse(func(r *colly.Response) {
		headers := make(map[string]string)
		for k, v := range *r.Headers {
			headers[k] = strings.Join(v, ", ")
		}

		page := &CrawledPage{
			URL:          r.Request.URL.String(),
			StatusCode:   r.StatusCode,
			HTML:         r.Body,
			Headers:      headers,
			ResponseTime: time.Since(r.Ctx.GetAny("start_time").(time.Time)),
		}
		
		if original := r.Ctx.Get("original_url"); r.Request.URL.String() != original {
			page.RedirectChain = append(page.RedirectChain, original, r.Request.URL.String())
		}

		if renderJS {
			rendered, err := RenderPage(r.Request.URL.String())
			if err == nil {
				page.HTML = []byte(rendered)
			}
		}

		pages = append(pages, page)
	})

	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		link := e.Request.AbsoluteURL(e.Attr("href"))
		if link == "" {
			return
		}

		// Strip fragments and redundant tracking query parameters
		parsedLink, err := url.Parse(link)
		if err != nil {
			return
		}
		parsedLink.Fragment = ""
		cleanLink := parsedLink.String()

		// Only visit links from the same domain
		linkHost := parsedLink.Host
		if linkHost != domain && linkHost != apexDomain && linkHost != wwwDomain {
			return
		}

		if len(pages) < maxPages && !visited[cleanLink] {
			visited[cleanLink] = true
			e.Request.Visit(cleanLink)
		}
	})

	c.OnRequest(func(r *colly.Request) {
		if len(pages) >= maxPages {
			r.Abort()
		}
		r.Ctx.Put("start_time", time.Now())
		r.Ctx.Put("original_url", r.URL.String())
		r.Ctx.Put("links", []string{})
	})
	
	visited[seedURL] = true
	err = c.Visit(seedURL)
	return pages, err
}
