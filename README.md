# RMM System

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://golang.org/)
[![Vue Version](https://img.shields.io/badge/Vue-3.5-4FC08D?logo=vue.js&logoColor=white)](https://vuejs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-8.0-646CFF?logo=vite&logoColor=white)](https://vitejs.dev/)
[![TailwindCSS](https://img.shields.io/badge/TailwindCSS-3.4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A modern, full-stack **Remote Monitoring and Management (RMM)** solution built with a Golang microservice architecture and a reactive Vue 3 dashboard. Designed for IT professionals to manage endpoints, execute commands, deploy scripts, and establish remote desktop sessions securely.

---

## 📖 Table of Contents

- [Architecture Overview](#-architecture-overview)
- [✨ Key Features](#-key-features)
- [🛠 Tech Stack](#-tech-stack)
- [🚀 Getting Started](#-getting-started)
  - [Prerequisites](#prerequisites)
  - [Configuration](#configuration)
  - [Running Locally (Development)](#running-locally-development)
  - [Running with Docker (Production)](#running-with-docker-production)
- [📂 Project Structure](#-project-structure)
- [🔌 API & WebSocket Reference](#-api--websocket-reference)
- [🖥 Dashboard UI Components](#-dashboard-ui-components)
- [🤝 Contributing](#-contributing)
- [📄 License](#-license)

---

## 🏗 Architecture Overview

The system follows a **Client-Server** model with a persistent **WebSocket** connection for real-time command and control.

```mermaid
graph TD
    subgraph "User Interface"
        Dashboard[🖥 RMM Dashboard<br/>Vue 3 + TS + Vite]
    end

    subgraph "Control Plane"
        Backend[⚙️ RMM Backend<br/>Golang + Gorilla/WS + GORM]
        DB[(🗄 Database<br/>PostgreSQL/SQLite)]
    end

    subgraph "Managed Endpoints"
        Agent1[🤖 RMM Agent v1.0<br/>Windows/Linux/macOS]
        Agent2[🤖 RMM Agent v1.0]
        AgentN[🤖 RMM Agent v1.0]
    end

    Dashboard <-- HTTPS / REST + WS --> Backend
    Backend <-- ORM --> DB
    Backend <-- Persistent WS (TLS) --> Agent1
    Backend <-- Persistent WS (TLS) --> Agent2
    Backend <-- Persistent WS (TLS) --> AgentN
    
    style Dashboard fill:#4FC08D,color:#fff
    style Backend fill:#00ADD8,color:#fff
    style Agent1 fill:#FFA500,color:#fff
    style Agent2 fill:#FFA500,color:#fff
    style AgentN fill:#FFA500,color:#fff
```

### Data Flow
1.  **Agent Bootstrap**: Agent reads `agent_token.txt`, connects to Backend WebSocket Hub (`/ws/agent`).
2.  **Registration**: Backend validates token, registers Device in DB, assigns Site/User.
3.  **Command & Control**: Dashboard sends REST request -> Backend pushes command via Agent's WS connection -> Agent executes -> Result streamed back via WS -> Backend persists/logs -> Dashboard updates via Polling/WS.
4.  **Remote Desktop**: Dashboard requests session -> Backend proxies/validates -> Guacamole tunnel established via `guacamole-common-js`.

---

## ✨ Key Features

| Category | Features |
| :--- | :--- |
| **🖥 Device Management** | Real-time inventory (OS, CPU, RAM, Disk, Network), Online/Offline status, Grouping by Sites. |
| **⚡ Remote Execution** | Run shell commands (PowerShell/Bash) instantly via WebSocket. Streaming output support. |
| **📜 Script Management** | Upload, version, and deploy scripts (PS1, SH, BAT, PY) to single or bulk devices. |
| **📁 File Operations** | Upload/Download files via WebSocket streaming (no HTTP overhead for large files). |
| **🖱 Remote Desktop** | Browser-based RDP/VNC integration using **Apache Guacamole** client (`guacamole-common-js`). |
| **📊 Telemetry & Monitoring** | Live CPU/RAM/Disk charts, Process listing, Service management. |
| **🔐 Multi-Tenancy** | Sites, Role-Based Access Control (Admin, Technician, Read-Only). |
| **🐳 Containerized** | Single `docker-compose.yml` for full stack deployment (Backend, DB, Dashboard, Guacd). |

---

## 🛠 Tech Stack

### Backend (`rmm-backend`)
- **Language**: Go 1.22+
- **Router**: `chi` / Standard Library (High performance)
- **WebSocket**: `gorilla/websocket` (Custom Hub implementation for agent multiplexing)
- **Database**: GORM (Supports PostgreSQL, SQLite, MySQL)
- **Auth**: JWT (Access/Refresh tokens), Bcrypt hashing.
- **Config**: `viper` / `.env` support.

### Agent (`rmm-agent`)
- **Language**: Go 1.22+ (Cross-compiled for Win/Linux/Darwin)
- **Communication**: Persistent WebSocket with auto-reconnect & exponential backoff.
- **Capabilities**: System info collection (gopsutil), Command execution, File transfer, Script running.

### Dashboard (`rmm-dashboard`)
- **Framework**: Vue 3 (Composition API + `<script setup>`)
- **Language**: TypeScript (Strict mode)
- **Build Tool**: Vite 8
- **Styling**: TailwindCSS 3 + `tailwindcss-animate`
- **UI Kit**: **Reka UI** (Headless, accessible components) + Custom `shadcn-vue` style wrappers.
- **Icons**: `lucide-vue-next`
- **State/Utils**: `@vueuse/core`, `axios`, `vue-router 4`.
- **Remote Desktop**: `guacamole-common-js` (Client-side Guacamole protocol handler).

### Infrastructure (`rmm-infra`)
- **Orchestration**: Docker Compose v3.8+
- **Services**: `backend`, `frontend`, `db (postgres)`, `guacd` (Guacamole daemon).

---

## 🚀 Getting Started

### Prerequisites
- **Go** >= 1.22
- **Node.js** >= 20 (LTS recommended)
- **Docker** & **Docker Compose** (for production/infra)
- **PostgreSQL** 15+ (if running backend locally without Docker)

### Configuration

#### 1. Backend (`rmm-backend/.env`)
Copy `.env.example` to `.env` and configure:
```ini
# Server
SERVER_PORT=8080
ENVIRONMENT=development

# Database (PostgreSQL)
DB_HOST=localhost
DB_PORT=5432
DB_USER=rmm_user
DB_PASSWORD=strong_password
DB_NAME=rmm_db
DB_SSL_MODE=disable

# JWT
JWT_SECRET=your_super_secret_key_min_32_chars
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=72h

# Agent WebSocket
WS_AGENT_PATH=/ws/agent
WS_DASHBOARD_PATH=/ws/dashboard

# Guacamole (Remote Desktop)
GUACD_HOST=guacd
GUACD_PORT=4822
```

#### 2. Agent (`rmm-agent/agent_token.txt`)
Place a valid enrollment token (generated via Backend API or Seeder) in this file.
```
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

---

### Running Locally (Development)

#### Terminal 1: Database & Guacd (Docker)
```bash
cd rmm-infra
docker-compose up -d db guacd
```

#### Terminal 2: Backend
```bash
cd rmm-backend
go mod tidy
go run cmd/server/main.go
# Server starts on http://localhost:8080
```

#### Terminal 3: Dashboard
```bash
cd rmm-dashboard
npm install
npm run dev
# Dashboard starts on http://localhost:5173 (proxy configured for /api -> localhost:8080)
```

#### Terminal 4: Agent (Optional - Cross Compile)
```bash
cd rmm-agent
# Linux
GOOS=linux GOARCH=amd64 go build -o rmm-agent-linux main.go telemetry.go

# Windows
GOOS=windows GOARCH=amd64 go build -o rmm-agent.exe main.go telemetry.go

# Run (ensure agent_token.txt exists)
./rmm-agent-linux
```

---

### Running with Docker (Production)

The `rmm-infra/docker-compose.yml` builds all images and orchestrates the stack.

```bash
cd rmm-infra
docker-compose up -d --build
```

**Services Exposed:**
- **Dashboard**: `http://localhost:80` (Nginx serving static files + proxying `/api`, `/ws`)
- **Backend API**: Internal only (port 8080)
- **Database**: Internal only (port 5432)
- **Guacd**: Internal only (port 4822)

---

## 📂 Project Structure

```text
Rmm-System/
├── rmm-agent/              # Go Agent (Deploy to endpoints)
│   ├── main.go             # Entry point, WS connection lifecycle
│   ├── telemetry.go        # System info collection (gopsutil)
│   ├── agent_token.txt     # Enrollment token (gitignored usually)
│   └── go.mod
│
├── rmm-backend/            # Go API & WebSocket Server
│   ├── cmd/server/main.go  # App entry, DI, Router setup
│   ├── internal/
│   │   ├── config/         # Viper config loading
│   │   ├── controllers/    # HTTP Handlers (Agent, Command, Device, File, Script, RDP, WS)
│   │   ├── models/         # GORM Models (Device, Script, Site, User)
│   │   ├── routes/         # Chi Router definitions
│   │   └── websocket/      # Hub, Client, Message routing (Agent <-> Dashboard)
│   └── go.mod
│
├── rmm-dashboard/          # Vue 3 Admin Panel
│   ├── src/
│   │   ├── components/
│   │   │   ├── layout/     # Header, Sidebar, MainLayout
│   │   │   └── ui/         # Reusable UI primitives (Button, Table, Dialog, Select, etc.)
│   │   ├── views/          # Page components (Dashboard, Endpoints, RemoteControl)
│   │   ├── router/         # Vue Router config + Guards
│   │   ├── lib/
