# Daedalus (Δαίδαλος) — Unified Web Intelligence & Cyber Defense Platform

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![SvelteKit](https://img.shields.io/badge/SvelteKit-2.0+-FF3E00?style=flat&logo=svelte)](https://kit.svelte.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![GitHub Project](https://img.shields.io/badge/GitHub%20Project-Daedalus%20Ecosystem-blue?style=flat&logo=github)](https://github.com/users/christoskataxenos/projects/3/views/1?layout_template=board)

Daedalus is the unified open-source platform that bridges Technical SEO Intelligence and Automated Cyber Defense & Compliance into a single, high-performance cockpit dashboard. Named after the mythical Greek master craftsman and architect of the Labyrinth, Daedalus serves as the central hub orchestrating specialized sub-engines to audit, protect, and optimize modern web infrastructures.

---

## The Daedalus Ecosystem

Daedalus is designed around a modular multi-repo architecture. All roadmap initiatives, issues, and milestones are tracked collaboratively on the centralized [Daedalus Ecosystem Project Board](https://github.com/users/christoskataxenos/projects/3/views/1?layout_template=board).

```
                            ┌─────────────────────────────────────────┐
                            │          DAEDALUS PLATFORM HUB          │
                            │   Unified Cockpit Dashboard (SvelteKit) │
                            │     Go Orchestration & REST API Core    │
                            └────────────────────┬────────────────────┘
                                                 │
                      ┌──────────────────────────┴──────────────────────────┐
                      ▼                                                     ▼
     ┌─────────────────────────────────┐                   ┌─────────────────────────────────┐
     │      DIKASTIS SUBPROJECT        │                   │       ARACHNE SUBPROJECT        │
     │  Automated Cyber Defense &      │                   │  Deep Web Crawler, Technical    │
     │  Compliance Engine (ISO 27001)  │                   │  SEO & AI Growth Advisor        │
     │  github.com/.../dikastis        │                   │  github.com/.../arachne         │
     └─────────────────────────────────┘                   └─────────────────────────────────┘
```

### Core Subprojects

* [Dikastis (Δικαστής)](https://github.com/christoskataxenos/dikastis): The Cyber Defense Judge. Multi-scanner vulnerability aggregator (Checkov, Gitleaks, Semgrep, Trivy), ISO 27001 compliance scoring, passive HTTP web header audit, and zero-knowledge local key vault.
* [Arachne (Αράχνη)](https://github.com/christoskataxenos/arachne): The Web Crawler. Deep SEO crawler, headless Chrome (Rod) JavaScript rendering, 12+ on-page/technical SEO checks, competitor side-by-side analysis, and streaming AI recommendations.

---

## Key Features

* Unified Cockpit Dashboard: Single-pane-of-glass UI powered by SvelteKit and Go `embed.FS` for zero-configuration, single-binary deployments.
* Deep Technical SEO Auditing: Comprehensive website crawl, broken link detection, structured data validation (Open Graph, Twitter, JSON-LD), and real-time health grading (A+ to F).
* Automated Security & Compliance Radar: Aggregated static analysis (SAST, SCA, Secrets, IaC) mapped directly to ISO/IEC 27001:2022 security controls.
* Live Web Endpoint Radar: Passive security header inspection (CSP, HSTS, X-Frame-Options), TLS cipher strength testing, and one-click hardened Nginx/Apache configuration generators.
* AI Remediation & Mentor Engine: Real-time Server-Sent Events (SSE) streaming suggestions for both code vulnerability fixes and SEO copy optimization via local Ollama or NVIDIA NIM.
* Historical Snapshots & Diffing: Pure Go SQLite storage engine tracking audit posture and SEO metric progression over time.

---

## Quick Start

### Prerequisites

* Go 1.21 or higher installed (`go version`)
* Node.js 18+ and npm installed (`node -v`, `npm -v`)
* Git installed

---

### Linux and macOS

```bash
# 1. Clone the repository
git clone https://github.com/christoskataxenos/daedalus.git
cd daedalus

# 2. Build the embedded SvelteKit dashboard
cd dashboard
npm install
npm run build
cd ..

# 3. Compile the standalone binary
go build -o daedalus ./cmd/main.go

# 4. Run the platform
./daedalus --port 8090
```

---

### Windows (PowerShell / Command Prompt)

```powershell
# 1. Clone the repository
git clone https://github.com/christoskataxenos/daedalus.git
cd daedalus

# 2. Build the embedded SvelteKit dashboard
cd dashboard
npm install
npm run build
cd ..

# 3. Compile the executable
go build -o daedalus.exe ./cmd/main.go

# 4. Run the platform
.\daedalus.exe --port 8090
```

Once running, open your web browser and navigate to `http://localhost:8090`.

---

## Architecture & Tech Stack

| Layer | Technologies | Purpose |
| :--- | :--- | :--- |
| Backend Core | Go (`net/http`, pure-Go SQLite) | High-concurrency orchestration, API routing, scan persistence |
| Frontend UI | SvelteKit 2 + Svelte 5 + Tailwind CSS | Responsive, real-time reactive dashboard |
| SEO Subsystem | Colly v2, goquery, Rod CDP | Deep page crawling & headless JavaScript rendering |
| Security Subsystem | Dikastis Engine, TLS Analyzer | Multi-scanner parsing, passive web auditing, compliance scorecards |
| AI Intelligence | Ollama (Local Air-Gapped) / NVIDIA NIM | Streaming remediation plans and actionable fix suggestions |

---

## REST API Reference

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Service health status check |
| `POST` | `/api/v1/seo/crawl` | Trigger a new SEO crawl and analysis session |
| `GET` | `/api/v1/seo/scans` | Retrieve historical SEO crawl snapshots |
| `GET` | `/api/v1/seo/scans/:id` | Fetch full report and issue findings for a specific SEO crawl |
| `POST` | `/api/v1/security/scan` | Execute a security and compliance audit |
| `GET` | `/api/v1/security/compliance` | Get ISO 27001 compliance score and active controls |
| `POST` | `/api/v1/ai/remediation` | Stream real-time AI remediation recommendations via SSE |

---

## Ecosystem Roadmap & Contributions

All development tasks, feature requests, and issue tracking across Daedalus, Dikastis, and Arachne are organized in the central GitHub Project:

[View the Daedalus Ecosystem Kanban Board](https://github.com/users/christoskataxenos/projects/3/views/1?layout_template=board)

Contributions, issues, and feature requests are welcome. Feel free to open an issue or pull request in any of the ecosystem repositories.

---

## License

This project is licensed under the terms of the [MIT License](LICENSE).  
Copyright (c) 2026 Christos Kataxenos.
