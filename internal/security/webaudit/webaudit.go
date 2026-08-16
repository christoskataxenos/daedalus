package webaudit

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/christoskataxenos/daedalus/internal/security/models"
)

// HeaderCheck represents an individual security header evaluation
type HeaderCheck struct {
	Header      string `json:"header"`
	Value       string `json:"value"`
	Status      string `json:"status"` // "passed", "warning", "failed"
	Severity    string `json:"severity"` // "critical", "high", "medium", "low", "info"
	Description string `json:"description"`
	Remediation string `json:"remediation"`
}

// TLSSummary holds certificate and connection security details
type TLSSummary struct {
	Supported      bool      `json:"supported"`
	Version        string    `json:"version"`
	CipherSuite    string    `json:"cipher_suite"`
	Issuer         string    `json:"issuer"`
	Subject        string    `json:"subject"`
	ExpiresAt      time.Time `json:"expires_at"`
	DaysRemaining  int       `json:"days_remaining"`
	IsExpired      bool      `json:"is_expired"`
	ExpiringSoon   bool      `json:"expiring_soon"`
}

// CookieCheck represents cookie security posture
type CookieCheck struct {
	Name     string `json:"name"`
	Secure   bool   `json:"secure"`
	HTTPOnly bool   `json:"http_only"`
	SameSite string `json:"same_site"`
	Status   string `json:"status"`
}

// WebAuditResult contains the complete live web evaluation
type WebAuditResult struct {
	TargetURL       string        `json:"target_url"`
	FinalURL        string        `json:"final_url"`
	StatusCode      int           `json:"status_code"`
	Grade           string        `json:"grade"` // "A+", "A", "B", "C", "D", "F"
	Score           int           `json:"score"` // 0 - 100
	PassedCount     int           `json:"passed_count"`
	WarningCount    int           `json:"warning_count"`
	FailedCount     int           `json:"failed_count"`
	TLS             TLSSummary    `json:"tls"`
	Headers         []HeaderCheck `json:"headers"`
	Cookies         []CookieCheck `json:"cookies"`
	ServerHeader    string        `json:"server_header"`
	Findings        []models.Finding `json:"findings"`
	AuditedAt       time.Time     `json:"audited_at"`
}

// AuditLiveEndpoint performs a passive security posture scan on a live URL
func AuditLiveEndpoint(rawURL string) (*WebAuditResult, error) {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	var tlsDetails TLSSummary
	tlsConfig := &tls.Config{
		InsecureSkipVerify: false,
		MinVersion:         tls.VersionTLS12,
	}

	tr := &http.Transport{
		TLSClientConfig:       tlsConfig,
		ResponseHeaderTimeout: 10 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ForceAttemptHTTP2:     true,
	}

	client := &http.Client{
		Transport: tr,
		Timeout:   12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		// Smart Fallback: If apex domain (e.g. eap.gr) timed out, retry with www.eap.gr
		host := parsed.Hostname()
		if !strings.HasPrefix(host, "www.") && !strings.Contains(host, "localhost") {
			fallbackURL := fmt.Sprintf("%s://www.%s%s", parsed.Scheme, host, parsed.RequestURI())
			if _, pErr := url.Parse(fallbackURL); pErr == nil {
				fbTLSConfig := &tls.Config{
					InsecureSkipVerify: false,
					MinVersion:         tls.VersionTLS12,
				}
				fbTr := &http.Transport{
					TLSClientConfig:       fbTLSConfig,
					ResponseHeaderTimeout: 8 * time.Second,
					TLSHandshakeTimeout:   8 * time.Second,
					ForceAttemptHTTP2:     true,
				}
				fbClient := &http.Client{
					Transport: fbTr,
					Timeout:   10 * time.Second,
				}
				fbReq, fbErr := http.NewRequest("GET", fallbackURL, nil)
				if fbErr == nil {
					fbReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
					fbReq.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
					if fbResp, fbDoErr := fbClient.Do(fbReq); fbDoErr == nil {
						resp = fbResp
						rawURL = fallbackURL
						err = nil
					}
				}
			}
		}
	}

	if err != nil {
		return nil, fmt.Errorf("failed to reach endpoint (%s): %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		cert := resp.TLS.PeerCertificates[0]
		now := time.Now()
		days := int(cert.NotAfter.Sub(now).Hours() / 24)

		var tlsVer string
		switch resp.TLS.Version {
		case tls.VersionTLS13:
			tlsVer = "TLS 1.3"
		case tls.VersionTLS12:
			tlsVer = "TLS 1.2"
		case tls.VersionTLS11:
			tlsVer = "TLS 1.1 (Deprecated)"
		case tls.VersionTLS10:
			tlsVer = "TLS 1.0 (Insecure)"
		default:
			tlsVer = fmt.Sprintf("TLS (%x)", resp.TLS.Version)
		}

		tlsDetails = TLSSummary{
			Supported:     true,
			Version:       tlsVer,
			CipherSuite:   tls.CipherSuiteName(resp.TLS.CipherSuite),
			Issuer:        cert.Issuer.CommonName,
			Subject:       cert.Subject.CommonName,
			ExpiresAt:     cert.NotAfter,
			DaysRemaining: days,
			IsExpired:     days < 0,
			ExpiringSoon:  days >= 0 && days < 20,
		}
	} else if strings.HasPrefix(rawURL, "https://") {
		tlsDetails = TLSSummary{Supported: false}
	}

	res := &WebAuditResult{
		TargetURL:    rawURL,
		FinalURL:     resp.Request.URL.String(),
		StatusCode:   resp.StatusCode,
		TLS:          tlsDetails,
		AuditedAt:    time.Now(),
		ServerHeader: resp.Header.Get("Server"),
	}

	var findings []models.Finding
	score := 100

	// 1. Evaluate Strict-Transport-Security (HSTS)
	hsts := resp.Header.Get("Strict-Transport-Security")
	if hsts != "" {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "Strict-Transport-Security",
			Value:       hsts,
			Status:      "passed",
			Severity:    "high",
			Description: "Enforces secure HTTPS connections and defends against SSL stripping attacks.",
			Remediation: "Configured properly.",
		})
		res.PassedCount++
	} else {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "Strict-Transport-Security",
			Value:       "Missing",
			Status:      "failed",
			Severity:    "high",
			Description: "Protects users against downgrade attacks and SSL stripping.",
			Remediation: "Add header: Strict-Transport-Security: max-age=31536000; includeSubDomains; preload",
		})
		res.FailedCount++
		score -= 15
		findings = append(findings, models.Finding{
			RuleID:    "WEB-HSTS-MISSING",
			Severity:  "high",
			FilePath:  rawURL,
			LineStart: 1,
			Message:   "HTTP Strict Transport Security (HSTS) header is missing. Man-in-the-Middle SSL stripping possible.",
		})
	}

	// 2. Evaluate Content-Security-Policy (CSP)
	csp := resp.Header.Get("Content-Security-Policy")
	if csp != "" {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "Content-Security-Policy",
			Value:       csp,
			Status:      "passed",
			Severity:    "critical",
			Description: "Restricts resource loading domains, blocking Cross-Site Scripting (XSS) and data injection.",
			Remediation: "Configured properly.",
		})
		res.PassedCount++
	} else {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "Content-Security-Policy",
			Value:       "Missing",
			Status:      "failed",
			Severity:    "high",
			Description: "Mitigates XSS attacks and restricts malicious external script execution.",
			Remediation: "Define a strict Content-Security-Policy header restricting script-src, object-src, and default-src.",
		})
		res.FailedCount++
		score -= 20
		findings = append(findings, models.Finding{
			RuleID:    "WEB-CSP-MISSING",
			Severity:  "high",
			FilePath:  rawURL,
			LineStart: 1,
			Message:   "Content-Security-Policy (CSP) header is missing. Application is vulnerable to Cross-Site Scripting (XSS) injection.",
		})
	}

	// 3. Evaluate X-Frame-Options (Clickjacking)
	xfo := resp.Header.Get("X-Frame-Options")
	if xfo != "" || strings.Contains(strings.ToLower(csp), "frame-ancestors") {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "X-Frame-Options",
			Value:       xfo,
			Status:      "passed",
			Severity:    "medium",
			Description: "Prevents UI redressing and Clickjacking by forbidding iframe rendering.",
			Remediation: "Configured properly.",
		})
		res.PassedCount++
	} else {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "X-Frame-Options",
			Value:       "Missing",
			Status:      "failed",
			Severity:    "medium",
			Description: "Protects users against Clickjacking attacks where UI is overlaid inside malicious frames.",
			Remediation: "Add header: X-Frame-Options: DENY (or SAMEORIGIN)",
		})
		res.FailedCount++
		score -= 10
		findings = append(findings, models.Finding{
			RuleID:    "WEB-X-FRAME-OPTIONS-MISSING",
			Severity:  "medium",
			FilePath:  rawURL,
			LineStart: 1,
			Message:   "X-Frame-Options header is missing. Site can be embedded in malicious iframes (Clickjacking).",
		})
	}

	// 4. Evaluate X-Content-Type-Options
	xcto := resp.Header.Get("X-Content-Type-Options")
	if strings.EqualFold(xcto, "nosniff") {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "X-Content-Type-Options",
			Value:       xcto,
			Status:      "passed",
			Severity:    "medium",
			Description: "Instructs browsers not to MIME-sniff away from the declared content-type.",
			Remediation: "Configured properly.",
		})
		res.PassedCount++
	} else {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "X-Content-Type-Options",
			Value:       "Missing or Not 'nosniff'",
			Status:      "failed",
			Severity:    "medium",
			Description: "Prevents browsers from interpreting files as executable scripts if MIME type is text/plain.",
			Remediation: "Add header: X-Content-Type-Options: nosniff",
		})
		res.FailedCount++
		score -= 10
		findings = append(findings, models.Finding{
			RuleID:    "WEB-XCTO-MISSING",
			Severity:  "medium",
			FilePath:  rawURL,
			LineStart: 1,
			Message:   "X-Content-Type-Options header missing. Browser MIME-sniffing exploits possible.",
		})
	}

	// 5. Evaluate Referrer-Policy
	rp := resp.Header.Get("Referrer-Policy")
	if rp != "" {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "Referrer-Policy",
			Value:       rp,
			Status:      "passed",
			Severity:    "low",
			Description: "Controls how much referrer information is sent when navigating between links.",
			Remediation: "Configured properly.",
		})
		res.PassedCount++
	} else {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "Referrer-Policy",
			Value:       "Missing",
			Status:      "warning",
			Severity:    "low",
			Description: "Prevents sensitive URL queries or tokens from leaking in the Referer header.",
			Remediation: "Add header: Referrer-Policy: strict-origin-when-cross-origin",
		})
		res.WarningCount++
		score -= 5
	}

	// 6. Evaluate Permissions-Policy
	pp := resp.Header.Get("Permissions-Policy")
	if pp != "" {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "Permissions-Policy",
			Value:       pp,
			Status:      "passed",
			Severity:    "low",
			Description: "Restricts browser APIs (Camera, Microphone, Geolocation, USB) on the page.",
			Remediation: "Configured properly.",
		})
		res.PassedCount++
	} else {
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "Permissions-Policy",
			Value:       "Missing",
			Status:      "warning",
			Severity:    "low",
			Description: "Restricts browser device access (geolocation, camera, microphone) for third parties.",
			Remediation: "Add header: Permissions-Policy: camera=(), microphone=(), geolocation=()",
		})
		res.WarningCount++
		score -= 5
	}

	// 7. Evaluate Server Information Disclosure
	serverHdr := resp.Header.Get("Server")
	xPowered := resp.Header.Get("X-Powered-By")
	if serverHdr != "" || xPowered != "" {
		leak := serverHdr
		if xPowered != "" {
			leak += " | " + xPowered
		}
		res.Headers = append(res.Headers, HeaderCheck{
			Header:      "Information Disclosure (Server / X-Powered-By)",
			Value:       leak,
			Status:      "warning",
			Severity:    "low",
			Description: "Reveals exact backend web server and language version to potential attackers.",
			Remediation: "Hide or mask the Server header and remove X-Powered-By in web server configuration.",
		})
		res.WarningCount++
		score -= 5
		findings = append(findings, models.Finding{
			RuleID:    "WEB-SERVER-INFO-DISCLOSURE",
			Severity:  "low",
			FilePath:  rawURL,
			LineStart: 1,
			Message:   fmt.Sprintf("Server header reveals infrastructure: %s", leak),
		})
	}

	// 8. Evaluate Cookies
	for _, c := range resp.Cookies() {
		sameSite := "None"
		switch c.SameSite {
		case http.SameSiteStrictMode:
			sameSite = "Strict"
		case http.SameSiteLaxMode:
			sameSite = "Lax"
		}

		status := "passed"
		if !c.Secure || !c.HttpOnly {
			status = "warning"
			score -= 5
			res.WarningCount++
		} else {
			res.PassedCount++
		}

		res.Cookies = append(res.Cookies, CookieCheck{
			Name:     c.Name,
			Secure:   c.Secure,
			HTTPOnly: c.HttpOnly,
			SameSite: sameSite,
			Status:   status,
		})
	}

	// SSL Expiration evaluation
	if tlsDetails.Supported {
		if tlsDetails.IsExpired {
			score = 0
			res.Grade = "F"
			findings = append(findings, models.Finding{
				RuleID:    "WEB-TLS-EXPIRED",
				Severity:  "critical",
				FilePath:  rawURL,
				LineStart: 1,
				Message:   "SSL/TLS Certificate has expired! Immediate renewal required.",
			})
		} else if tlsDetails.ExpiringSoon {
			score -= 20
			findings = append(findings, models.Finding{
				RuleID:    "WEB-TLS-EXPIRING-SOON",
				Severity:  "high",
				FilePath:  rawURL,
				LineStart: 1,
				Message:   fmt.Sprintf("SSL/TLS Certificate expires in %d days.", tlsDetails.DaysRemaining),
			})
		}
	} else if strings.HasPrefix(rawURL, "http://") {
		score -= 30
		res.FailedCount++
	}

	if score < 0 {
		score = 0
	}
	res.Score = score

	// Calculate Grade
	switch {
	case score >= 90:
		res.Grade = "A+"
	case score >= 80:
		res.Grade = "A"
	case score >= 70:
		res.Grade = "B"
	case score >= 55:
		res.Grade = "C"
	case score >= 40:
		res.Grade = "D"
	default:
		res.Grade = "F"
	}

	res.Findings = findings
	return res, nil
}
