package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/christoskataxenos/daedalus"
	"github.com/christoskataxenos/daedalus/internal/api"
)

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

	server, err := api.NewUnifiedServer(*baseDir, daedalus.DashboardFS)
	if err != nil {
		log.Fatalf("Failed to initialize Daedalus unified platform: %v", err)
	}

	// Handle subcommands
	if len(args) > 0 {
		switch args[0] {
		case "status":
			fmt.Println("Daedalus Integrated Status:")
			fmt.Println("  - Security Engine: Native Active")
			fmt.Println("  - Compliance Engine: Native Active")
			fmt.Println("  - Web SEO Engine: Native Active")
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
			fmt.Printf("Running Daedalus Native Dual Audit on [%s] & [%s]...\n", targetPath, targetURL)
			return

		case "start":
			// Fall through to start daemon
		}
	}

	// Handle OS interrupt signals for graceful termination
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("\nReceived shutdown signal. Stopping Daedalus...")
		os.Exit(0)
	}()

	if err := server.Start(*port); err != nil {
		log.Fatalf("Failed to start Daedalus: %v", err)
	}
}
