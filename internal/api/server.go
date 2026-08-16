package api

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/christoskataxenos/daedalus/internal/orchestrator"
)

type Server struct {
	supervisor  *orchestrator.Supervisor
	dashboardFS embed.FS
}

func NewServer(sup *orchestrator.Supervisor, dashFS embed.FS) *Server {
	return &Server{supervisor: sup, dashboardFS: dashFS}
}

func (s *Server) Start(port string) error {
	mux := http.NewServeMux()

	// Daedalus Unified API
	mux.HandleFunc("/api/v1/status", s.handleStatus)
	mux.HandleFunc("/api/v1/audit", s.handleAudit)

	// Reverse proxy routes to underlying Security Engine (:8080) and SEO Engine (:8090)
	dikastisURL, _ := url.Parse("http://localhost:8080")
	arachneURL, _ := url.Parse("http://localhost:8090")

	dikastisProxy := httputil.NewSingleHostReverseProxy(dikastisURL)
	arachneProxy := httputil.NewSingleHostReverseProxy(arachneURL)

	// Security & Compliance Endpoints
	mux.Handle("/api/v1/compliance/", dikastisProxy)
	mux.Handle("/api/v1/controls", dikastisProxy)
	mux.Handle("/api/v1/controls/", dikastisProxy)
	mux.Handle("/api/v1/scans", dikastisProxy)
	mux.Handle("/api/v1/scans/", dikastisProxy)
	mux.Handle("/api/v1/vulnerabilities", dikastisProxy)
	mux.Handle("/api/v1/vulnerabilities/", dikastisProxy)
	mux.Handle("/api/v1/webaudit/", dikastisProxy)
	mux.Handle("/api/v1/auth/", dikastisProxy)

	// Technical SEO Endpoints
	mux.Handle("/api/v1/scan", arachneProxy)
	mux.Handle("/api/v1/scan/", arachneProxy)
	mux.Handle("/api/v1/ai/", arachneProxy)

	// Static SPA Portal
	mux.HandleFunc("/", s.handleStatic)

	handler := s.corsMiddleware(mux)
	log.Printf("Daedalus Unified Suite running on http://localhost:%s\n", port)
	return http.ListenAndServe(":"+port, handler)
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	status := s.supervisor.GetStatus()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"suite":    "Daedalus",
		"version":  "1.0.0",
		"services": status,
	})
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req orchestrator.DualAuditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	res, err := s.supervisor.RunDualAudit(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	buildFS, err := fs.Sub(s.dashboardFS, "dashboard/build")
	if err != nil {
		// Provide clean embedded fallback HTML portal if dashboard isn't built yet
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Daedalus - DevSecOps & SEO Suite</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #0a0f1a; color: #e2e8f0; margin: 0; padding: 2rem; }
        .header { display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid rgba(255,255,255,0.08); padding-bottom: 1rem; margin-bottom: 2rem; }
        .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 1.5rem; max-width: 1100px; margin: 0 auto; }
        .card { background: #141b2d; border: 1px solid rgba(255,255,255,0.08); border-radius: 8px; padding: 1.5rem; }
        .btn { display: inline-block; background: #00d4aa; color: #0a0f1a; font-weight: bold; text-decoration: none; padding: 0.6rem 1.2rem; border-radius: 4px; margin-top: 1rem; }
    </style>
</head>
<body>
    <div class="header">
        <h2>Daedalus Suite</h2>
        <span>Unified Portal :8000</span>
    </div>
    <div class="grid">
        <div class="card">
            <h3>Dikastis (Security & Compliance)</h3>
            <p>Code vulnerability scanning (SAST/SCA), secrets detection, container audit and ISO 27001 evidence.</p>
            <a href="http://localhost:8080" target="_blank" class="btn">Open Dikastis (:8080)</a>
        </div>
        <div class="card">
            <h3>Arachne (Technical SEO & Intelligence)</h3>
            <p>Full web crawler, defect density health scoring, competitor diffs, and AI Master Strategy Studies.</p>
            <a href="http://localhost:8090" target="_blank" class="btn">Open Arachne (:8090)</a>
        </div>
    </div>
</body>
</html>`)
		return
	}

	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	file, err := buildFS.Open(strings.TrimPrefix(path, "/"))
	if err != nil {
		r.URL.Path = "/"
		http.FileServer(http.FS(buildFS)).ServeHTTP(w, r)
		return
	}
	file.Close()

	http.FileServer(http.FS(buildFS)).ServeHTTP(w, r)
}
