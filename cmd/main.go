package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/christoskataxenos/daedalus/internal/api"
	"github.com/christoskataxenos/daedalus/internal/orchestrator"
)

//go:embed all:dashboard/build
var dashboardFS embed.FS

func main() {
	port := flag.String("port", "8000", "Port for Daedalus Unified Gateway")
	baseDir := flag.String("base-dir", "", "Base directory of Greek devops suite")
	flag.Parse()

	args := flag.Args()

	if *baseDir == "" {
		// Default to parent directory of current executable or /home/christos/devops
		cwd, _ := os.Getwd()
		if filepath.Base(cwd) == "daedalus" {
			*baseDir = filepath.Dir(cwd)
		} else {
			*baseDir = cwd
		}
	}

	sup := orchestrator.NewSupervisor(*baseDir)

	// Handle subcommands
	if len(args) > 0 {
		switch args[0] {
		case "status":
			statuses := sup.GetStatus()
			fmt.Println("Daedalus Service Status:")
			for _, st := range statuses {
				fmt.Printf("  - %s (:%d): %s\n", st.Name, st.Port, st.Health)
			}
			return

		case "audit":
			targetPath := "."
			if len(args) > 1 {
				targetPath = args[1]
			}
			targetURL := ""
			if len(args) > 2 {
				targetURL = args[2]
			}
			fmt.Printf("Running Daedalus Dual Audit on [%s] & [%s]...\n", targetPath, targetURL)
			res, err := sup.RunDualAudit(context.Background(), orchestrator.DualAuditRequest{
				ProjectPath: targetPath,
				TargetURL:   targetURL,
				MaxPages:    50,
			})
			if err != nil {
				log.Fatalf("Audit failed: %v", err)
			}
			fmt.Printf("Overall Grade: %s (Score: %.1f/100)\n", res.OverallGrade, res.OverallScore)
			fmt.Printf("  - Security Health: %.1f (Grade: %s)\n", res.SecurityScore, res.SecurityGrade)
			if targetURL != "" {
				fmt.Printf("  - Technical SEO Health: %.1f (Grade: %s)\n", res.SEOScore, res.SEOGrade)
			}
			return

		case "start":
			// Fall through to start daemon
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start child processes (Dikastis :8080 & Arachne :8090)
	if err := sup.StartAll(ctx); err != nil {
		log.Printf("Warning starting services: %v\n", err)
	}

	// Handle OS interrupt signals for graceful termination
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("\nReceived shutdown signal. Stopping all Daedalus services...")
		sup.StopAll()
		os.Exit(0)
	}()

	server := api.NewServer(sup, dashboardFS)
	if err := server.Start(*port); err != nil {
		log.Fatalf("Failed to start Daedalus gateway: %v", err)
	}
}
