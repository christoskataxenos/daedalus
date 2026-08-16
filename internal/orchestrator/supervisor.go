package orchestrator

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type ServiceStatus struct {
	Name    string `json:"name"`
	Port    int    `json:"port"`
	Running bool   `json:"running"`
	Health  string `json:"health"`
	Error   string `json:"error,omitempty"`
}

type Supervisor struct {
	mu           sync.RWMutex
	dikastisCmd  *exec.Cmd
	arachneCmd   *exec.Cmd
	dikastisPort int
	arachnePort  int
	baseDir      string
}

func NewSupervisor(baseDir string) *Supervisor {
	return &Supervisor{
		dikastisPort: 8080,
		arachnePort:  8090,
		baseDir:      baseDir,
	}
}

func (s *Supervisor) StartAll(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dikastisBin := filepath.Join(s.baseDir, "dikastis", "dikastis")
	arachneBin := filepath.Join(s.baseDir, "arachne", "arachne")

	// 1. Start Dikastis
	if _, err := os.Stat(dikastisBin); err == nil {
		if !s.isPortListening(s.dikastisPort) {
			log.Printf("[Daedalus] Starting Dikastis service on :%d...\n", s.dikastisPort)
			cmd := exec.CommandContext(ctx, dikastisBin, "serve", "--port", fmt.Sprintf("%d", s.dikastisPort))
			cmd.Dir = filepath.Join(s.baseDir, "dikastis")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				log.Printf("[Daedalus] Warning: failed to spawn Dikastis: %v\n", err)
			} else {
				s.dikastisCmd = cmd
			}
		} else {
			log.Printf("[Daedalus] Dikastis already running on :%d\n", s.dikastisPort)
		}
	} else {
		log.Printf("[Daedalus] Dikastis binary not found at %s\n", dikastisBin)
	}

	// 2. Start Arachne
	if _, err := os.Stat(arachneBin); err == nil {
		if !s.isPortListening(s.arachnePort) {
			log.Printf("[Daedalus] Starting Arachne service on :%d...\n", s.arachnePort)
			cmd := exec.CommandContext(ctx, arachneBin, "--port", fmt.Sprintf("%d", s.arachnePort))
			cmd.Dir = filepath.Join(s.baseDir, "arachne")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				log.Printf("[Daedalus] Warning: failed to spawn Arachne: %v\n", err)
			} else {
				s.arachneCmd = cmd
			}
		} else {
			log.Printf("[Daedalus] Arachne already running on :%d\n", s.arachnePort)
		}
	} else {
		log.Printf("[Daedalus] Arachne binary not found at %s\n", arachneBin)
	}

	return nil
}

func (s *Supervisor) isPortListening(port int) bool {
	client := http.Client{Timeout: 1 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://localhost:%d/api/v1/health", port))
	if err == nil && resp.StatusCode == http.StatusOK {
		resp.Body.Close()
		return true
	}
	return false
}

func (s *Supervisor) GetStatus() []ServiceStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dikastisOk := s.isPortListening(s.dikastisPort)
	arachneOk := s.isPortListening(s.arachnePort)

	dikastisHealth := "offline"
	if dikastisOk {
		dikastisHealth = "healthy"
	}

	arachneHealth := "offline"
	if arachneOk {
		arachneHealth = "healthy"
	}

	return []ServiceStatus{
		{
			Name:    "Dikastis (Security & Compliance)",
			Port:    s.dikastisPort,
			Running: dikastisOk,
			Health:  dikastisHealth,
		},
		{
			Name:    "Arachne (SEO & Web Crawling)",
			Port:    s.arachnePort,
			Running: arachneOk,
			Health:  arachneHealth,
		},
	}
}

func (s *Supervisor) StopAll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.dikastisCmd != nil && s.dikastisCmd.Process != nil {
		log.Println("[Daedalus] Stopping Dikastis service...")
		s.dikastisCmd.Process.Kill()
	}
	if s.arachneCmd != nil && s.arachneCmd.Process != nil {
		log.Println("[Daedalus] Stopping Arachne service...")
		s.arachneCmd.Process.Kill()
	}
}
