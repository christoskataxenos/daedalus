package scanner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/christoskataxenos/daedalus/internal/security/models"
)

// Scanner interface for security tools
type Scanner interface {
	Name() string
	ScanType() string
	Run(ctx context.Context, projectPath string, outputDir string) (*ScanResult, error)
}

// ScanResult holds the result of a scan
type ScanResult struct {
	Scan     *models.Scan     `json:"scan"`
	Findings []models.Finding `json:"findings"`
	RawPath  string           `json:"raw_path"`
}

// BaseScanner provides common functionality
type BaseScanner struct {
	name      string
	scanType  string
	command   string
	args      []string
	parser    func([]byte) ([]models.Finding, error)
}

func (b *BaseScanner) Name() string      { return b.name }
func (b *BaseScanner) ScanType() string  { return b.scanType }

func (b *BaseScanner) Run(ctx context.Context, projectPath string, outputDir string) (*ScanResult, error) {
	startedAt := time.Now()
	
	targetDir := projectPath
	var tempCloneDir string

	// Check if target is a remote Git URL (e.g. https://github.com/... or git@github.com:...)
	if strings.HasPrefix(projectPath, "http://") || strings.HasPrefix(projectPath, "https://") || strings.HasPrefix(projectPath, "git@") {
		var err error
		tempCloneDir, err = os.MkdirTemp("", "dikastis-clone-*")
		if err != nil {
			return nil, fmt.Errorf("create temp clone dir: %w", err)
		}
		defer os.RemoveAll(tempCloneDir)

		cloneURL := projectPath
		ghToken := os.Getenv("GITHUB_TOKEN")
		if ghToken != "" && strings.HasPrefix(cloneURL, "https://github.com/") {
			cloneURL = strings.Replace(cloneURL, "https://github.com/", fmt.Sprintf("https://x-access-token:%s@github.com/", ghToken), 1)
		}

		cloneCmd := exec.CommandContext(ctx, "git", "-c", "core.askPass=echo", "-c", "credential.helper=", "clone", "--depth", "1", cloneURL, tempCloneDir)
		cloneCmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=echo", "SSH_ASKPASS=echo")
		if cloneOut, cloneErr := cloneCmd.CombinedOutput(); cloneErr != nil {
			return nil, fmt.Errorf("git clone failed (%v): %s", cloneErr, string(cloneOut))
		}
		targetDir = tempCloneDir
	}

	absProject, err := filepath.Abs(targetDir)
	if err != nil {
		absProject = targetDir
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}

	// Prepare command
	rawFile := filepath.Join(outputDir, fmt.Sprintf("%s-%d.json", b.name, startedAt.Unix()))
	var cmd *exec.Cmd
	var reportData []byte

	switch b.name {
	case "gitleaks":
		cmd = exec.CommandContext(ctx, b.command, "detect", "--source", absProject, "--report-path", rawFile, "--report-format", "json", "--redact")
	case "checkov":
		cmd = exec.CommandContext(ctx, b.command, "-d", absProject, "--output", "json", "--quiet")
	case "trivy":
		cmd = exec.CommandContext(ctx, b.command, "fs", absProject, "--format", "json", "--severity", "CRITICAL,HIGH,MEDIUM,LOW")
	case "semgrep":
		cmd = exec.CommandContext(ctx, b.command, "--config=p/security-audit", "--config=p/secrets", "--json", absProject)
	default:
		args := append([]string{}, b.args...)
		args = append(args, absProject)
		cmd = exec.CommandContext(ctx, b.command, args...)
	}

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Dir = absProject
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf
	cmdErr := cmd.Run()
	completedAt := time.Now()

	// If scanner wrote directly to rawFile, read from it, otherwise use pure stdout
	if fileBytes, readErr := os.ReadFile(rawFile); readErr == nil && len(fileBytes) > 0 {
		reportData = fileBytes
	} else {
		reportData = stdoutBuf.Bytes()
		_ = os.WriteFile(rawFile, reportData, 0644)
	}

	// Parse findings
	findings, parseErr := b.parser(reportData)
	if parseErr != nil {
		log.Printf("[%s] Parse error on output (%d bytes): %v", b.name, len(reportData), parseErr)
	}
	
	// Determine status
	status := "passed"
	if len(findings) > 0 {
		status = "failed"
	} else if cmdErr != nil && len(findings) == 0 {
		if exitErr, ok := cmdErr.(*exec.ExitError); !ok || exitErr.ExitCode() > 1 {
			status = "error"
		}
	}

	// Count severities
	crit, high, med, low := 0, 0, 0, 0
	for _, f := range findings {
		switch strings.ToLower(f.Severity) {
		case "critical":
			crit++
		case "high":
			high++
		case "medium":
			med++
		case "low":
			low++
		}
	}

	scan := &models.Scan{
		ProjectPath:   projectPath,
		ScanType:      b.scanType,
		ToolName:      b.name,
		Status:        status,
		FindingsCount: len(findings),
		CriticalCount: crit,
		HighCount:     high,
		MediumCount:   med,
		LowCount:      low,
		StartedAt:     startedAt,
		CompletedAt:   &completedAt,
		RawOutputPath: rawFile,
	}

	return &ScanResult{
		Scan:     scan,
		Findings: findings,
		RawPath:  rawFile,
	}, nil
}

// SemgrepScanner for SAST
func NewSemgrepScanner() *BaseScanner {
	return &BaseScanner{
		name:     "semgrep",
		scanType: "sast",
		command:  "semgrep",
		args:     []string{"--config=p/security-audit", "--config=p/secrets", "--json", "--error"},
		parser:   parseSemgrepOutput,
	}
}

func parseSemgrepOutput(output []byte) ([]models.Finding, error) {
	var result struct {
		Results []struct {
			CheckID   string `json:"check_id"`
			Path      string `json:"path"`
			Start     struct{ Line int `json:"line"` } `json:"start"`
			End       struct{ Line int `json:"line"` } `json:"end"`
			Extra     struct {
				Severity string `json:"severity"`
				Message  string `json:"message"`
			} `json:"extra"`
		} `json:"results"`
		Errors []string `json:"errors"`
	}
	
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, err
	}
	
	var findings []models.Finding
	for _, r := range result.Results {
		severity := strings.ToLower(r.Extra.Severity)
		if severity == "" {
			severity = "medium"
		}
		// Normalize severity
		switch severity {
		case "error", "critical":
			severity = "critical"
		case "warning":
			severity = "high"
		case "info":
			severity = "low"
		}
		
		findings = append(findings, models.Finding{
			RuleID:    r.CheckID,
			Severity:  severity,
			FilePath:  r.Path,
			LineStart: r.Start.Line,
			LineEnd:   r.End.Line,
			Message:   r.Extra.Message,
		})
	}
	return findings, nil
}

// TrivyScanner for SCA and container scanning
func NewTrivyScanner(scanType string) *BaseScanner {
	args := []string{"fs", "--format", "json", "--severity", "CRITICAL,HIGH,MEDIUM,LOW"}
	if scanType == "container" {
		args = []string{"image", "--format", "json", "--severity", "CRITICAL,HIGH,MEDIUM,LOW"}
	}
	return &BaseScanner{
		name:     "trivy",
		scanType: scanType,
		command:  "trivy",
		args:     args,
		parser:   parseTrivyOutput,
	}
}

func parseTrivyOutput(output []byte) ([]models.Finding, error) {
	var result struct {
		Results []struct {
			Target          string `json:"Target"`
			Vulnerabilities []struct {
				VulnerabilityID  string `json:"VulnerabilityID"`
				PkgName          string `json:"PkgName"`
				InstalledVersion string `json:"InstalledVersion"`
				FixedVersion     string `json:"FixedVersion"`
				Severity         string `json:"Severity"`
				Title            string `json:"Title"`
				Description      string `json:"Description"`
			} `json:"Vulnerabilities"`
			Misconfigurations []struct {
				ID          string `json:"ID"`
				Title       string `json:"Title"`
				Description string `json:"Description"`
				Severity    string `json:"Severity"`
				Message     string `json:"Message"`
				Resolution  string `json:"Resolution"`
				PrimaryURL  string `json:"PrimaryURL"`
				References  []string `json:"References"`
			} `json:"Misconfigurations"`
		} `json:"Results"`
	}
	
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, err
	}
	
	var findings []models.Finding
	for _, r := range result.Results {
		for _, v := range r.Vulnerabilities {
			findings = append(findings, models.Finding{
				RuleID:   v.VulnerabilityID,
				Severity: strings.ToLower(v.Severity),
				FilePath: r.Target,
				Message:  fmt.Sprintf("%s: %s (installed: %s, fixed: %s)", v.Title, v.Description, v.InstalledVersion, v.FixedVersion),
			})
		}
		for _, m := range r.Misconfigurations {
			findings = append(findings, models.Finding{
				RuleID:   m.ID,
				Severity: strings.ToLower(m.Severity),
				FilePath: r.Target,
				Message:  fmt.Sprintf("%s: %s", m.Title, m.Message),
			})
		}
	}
	return findings, nil
}

// GitleaksScanner for secrets
func NewGitleaksScanner() *BaseScanner {
	return &BaseScanner{
		name:     "gitleaks",
		scanType: "secrets",
		command:  "gitleaks",
		args:     []string{"detect", "--source", ".", "--report-format", "json", "--redact", "--verbose"},
		parser:   parseGitleaksOutput,
	}
}

func parseGitleaksOutput(output []byte) ([]models.Finding, error) {
	var leaks []struct {
		RuleID      string `json:"RuleID"`
		Description string `json:"Description"`
		File        string `json:"File"`
		StartLine   int    `json:"StartLine"`
		EndLine     int    `json:"EndLine"`
		Secret      string `json:"Secret"`
		Commit      string `json:"Commit"`
		Entropy     float64 `json:"Entropy"`
	}
	
	if err := json.Unmarshal(output, &leaks); err != nil {
		return nil, err
	}
	
	var findings []models.Finding
	for _, l := range leaks {
		findings = append(findings, models.Finding{
			RuleID:    l.RuleID,
			Severity:  "critical",
			FilePath:  l.File,
			LineStart: l.StartLine,
			LineEnd:   l.EndLine,
			Message:   fmt.Sprintf("Secret detected: %s", l.Description),
		})
	}
	return findings, nil
}

// CheckovScanner for IaC
func NewCheckovScanner() *BaseScanner {
	return &BaseScanner{
		name:     "checkov",
		scanType: "iac",
		command:  "checkov",
		args:     []string{"-d", ".", "--output", "json", "--quiet"},
		parser:   parseCheckovOutput,
	}
}

func parseCheckovOutput(output []byte) ([]models.Finding, error) {
	// Checkov output can be either a single object or an array of objects for multiple frameworks
	type checkovCheck struct {
		CheckID       string `json:"check_id"`
		CheckName     string `json:"check_name"`
		FilePath      string `json:"file_path"`
		FileLineRange []int  `json:"file_line_range"`
		Severity      *string `json:"severity"`
	}

	type checkovSection struct {
		Results struct {
			FailedChecks []checkovCheck `json:"failed_checks"`
		} `json:"results"`
	}

	var sections []checkovSection
	// Try unmarshaling as array
	if err := json.Unmarshal(output, &sections); err != nil {
		// Try unmarshaling as single object
		var single checkovSection
		if errSingle := json.Unmarshal(output, &single); errSingle != nil {
			return nil, errSingle
		}
		sections = append(sections, single)
	}

	var findings []models.Finding
	for _, sec := range sections {
		for _, c := range sec.Results.FailedChecks {
			lineStart, lineEnd := 0, 0
			if len(c.FileLineRange) >= 2 {
				lineStart, lineEnd = c.FileLineRange[0], c.FileLineRange[1]
			}
			sev := "medium"
			if c.Severity != nil && *c.Severity != "" {
				sev = strings.ToLower(*c.Severity)
			}
			findings = append(findings, models.Finding{
				RuleID:    c.CheckID,
				Severity:  sev,
				FilePath:  c.FilePath,
				LineStart: lineStart,
				LineEnd:   lineEnd,
				Message:   c.CheckName,
			})
		}
	}
	return findings, nil
}

// ScannerRegistry manages all scanners
type ScannerRegistry struct {
	scanners map[string]Scanner
}

func NewScannerRegistry() *ScannerRegistry {
	return &ScannerRegistry{
		scanners: map[string]Scanner{
			"semgrep":  NewSemgrepScanner(),
			"trivy":    NewTrivyScanner("sca"),
			"trivy-container": NewTrivyScanner("container"),
			"gitleaks": NewGitleaksScanner(),
			"checkov":  NewCheckovScanner(),
		},
	}
}

func (r *ScannerRegistry) Get(name string) (Scanner, bool) {
	s, ok := r.scanners[name]
	return s, ok
}

func (r *ScannerRegistry) All() []Scanner {
	scanners := make([]Scanner, 0, len(r.scanners))
	for _, s := range r.scanners {
		scanners = append(scanners, s)
	}
	return scanners
}

func (r *ScannerRegistry) ByScanType(scanType string) []Scanner {
	var result []Scanner
	for _, s := range r.scanners {
		if s.ScanType() == scanType {
			result = append(result, s)
		}
	}
	return result
}