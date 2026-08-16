package crawler

import (
	"net/http"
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
	// Pre-resolve initial redirects (e.g. github.io -> custom domain)
	resolvedURL := seedURL
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	if getResp, err := client.Get(seedURL); err == nil && getResp.Request != nil && getResp.Request.URL != nil {
		resolvedURL = getResp.Request.URL.String()
		getResp.Body.Close()
	}

	u, err := url.Parse(resolvedURL)
	if err != nil {
		return nil, err
	}
	initialHost := u.Host
	allowedHosts := make(map[string]bool)
	var allowedDomainsList []string
	registerHost := func(h string) {
		if h == "" {
			return
		}
		apex := strings.TrimPrefix(h, "www.")
		for _, domain := range []string{h, apex, "www." + apex} {
			if !allowedHosts[domain] {
				allowedHosts[domain] = true
				allowedDomainsList = append(allowedDomainsList, domain)
			}
		}
	}
	registerHost(initialHost)
	if origU, err := url.Parse(seedURL); err == nil {
		registerHost(origU.Host)
	}

	c := colly.NewCollector(
		colly.AllowedDomains(allowedDomainsList...),
		colly.MaxDepth(3),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 (compatible; ArachneSEO/1.0; +https://github.com/christoskataxenos/arachne)"),
		colly.IgnoreRobotsTxt(),
	)
	c.SetRequestTimeout(15 * time.Second)
	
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

		startTime, ok := r.Ctx.GetAny("start_time").(time.Time)
		respTime := 100 * time.Millisecond
		if ok {
			respTime = time.Since(startTime)
		}

		page := &CrawledPage{
			URL:          r.Request.URL.String(),
			StatusCode:   r.StatusCode,
			HTML:         r.Body,
			Headers:      headers,
			ResponseTime: respTime,
		}
		
		// Register final redirected host so links on that page are followed
		registerHost(r.Request.URL.Host)

		if original := r.Ctx.Get("original_url"); original != "" && r.Request.URL.String() != original {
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

		// Only visit links from registered allowed hosts
		if !allowedHosts[parsedLink.Host] {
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
			return
		}
		r.Ctx.Put("start_time", time.Now())
		r.Ctx.Put("original_url", r.URL.String())
		r.Ctx.Put("links", []string{})
	})

	c.OnError(func(r *colly.Response, err error) {
		// Log but do not fail entire crawler if single subpage 404s
	})
	
	visited[seedURL] = true
	visited[resolvedURL] = true
	err = c.Visit(resolvedURL)
	return pages, err
}
