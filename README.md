# TOPGO Platform

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.25.7-00ADD8.svg)](https://golang.org/)
[![Vue](https://img.shields.io/badge/Vue-3.4+-4FC08D.svg)](https://vuejs.org/)
[![Python](https://img.shields.io/badge/Python-3.10+-3776AB.svg)](https://python.org)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-336791.svg)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7+-DC382D.svg)](https://redis.io/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED.svg)](https://www.docker.com/)

**Unified AI Resource Management Platform**

[English](README.md) | [中文](README_CN.md)

</div>

---

## Overview

TOPGO Platform is an enterprise-grade unified AI resource management platform, integrating **Intelligent Scheduling Engine** and **Unified API Gateway** to provide comprehensive AI resource supply and management solutions for enterprises.

### Core Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   TOPGO Platform                        │
├─────────────────────────────────────────────────────────┤
│  ┌─────────────────────┐    ┌─────────────────────────┐ │
│  │  TOPGO Orchestrator │───→│   TOPGO Gateway        │ │
│  │  (Scheduling Engine)│    │    (API Gateway)      │ │
│  │                     │    │                        │ │
│  │ • Auto Registration │    │ • Smart Routing        │ │
│  │ • Health Detection │    │ • Usage Tracking       │ │
│  │ • Multi-dim Tags   │    │ • User Management      │ │
│  │ • Policy Engine    │    │ • Load Balancing       │ │
│  └─────────────────────┘    └─────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
```

| Component | Tech Stack | Function |
|-----------|------------|----------|
| **Gateway** | Go + Vue | API Gateway, Billing, User Management |
| **Orchestrator** | Python + Vue | Resource Scheduling, Rotation, Sync |

## Quick Start

### Docker Compose (Recommended)

```bash
# Clone project
git clone https://gitee.com/anbeime/api-token.git
cd api-token

# Start complete platform (Gateway + Orchestrator)
docker compose up -d
```

Visit http://localhost:8080 (Gateway) and http://localhost:8787 (Orchestrator)

### Deploy Separately

**Gateway (API Gateway):**
```bash
cd backend
docker compose up -d
```

**Orchestrator (Scheduling Engine):**
```bash
cd orchestrator
docker compose up -d
```

## Core Features

### TOPGO Gateway (Unified API Gateway)
- **Multi-Model Support** - Claude, OpenAI (Codex), Gemini
- **Resource Credential Management** - OAuth, API Key
- **Usage Tracking** - Usage-level tracking
- **Smart Routing** - GEO-based dynamic routing
- **User Management** - API Keys, Plans, Top-ups

### TOPGO Orchestrator (Intelligent Scheduling Engine)
- **Auto Registration** - Auto-create AI accounts
- **Smart Rotation** - Auto-schedule by available quota
- **Health Detection** - Real-time resource monitoring
- **Policy Engine** - Multi-dimensional routing policies
- **Gateway Sync** - Auto-push resources to gateway

## Resource Supply Flow

```
1. [Orchestrator] Auto register/manage AI resources
         ↓
2. [Orchestrator] Detect health, add tags
         ↓
3. [Orchestrator] Sync resources to Gateway
         ↓
4. [Gateway] Receive resources, provide API services
         ↓
5. [Users] Call AI services via API Keys
```

## Project Structure

```
api-token/
├── backend/              # TOPGO Gateway (Go)
│   ├── cmd/server/       # Entry point
│   ├── internal/         # Core logic
│   ├── frontend/         # Vue frontend
│   └── deploy/           # Deployment config
│
├── orchestrator/        # TOPGO Orchestrator (Python)
│   ├── src/              # Core logic
│   ├── web/              # Vue frontend
│   └── docs/             # Documentation
│
├── docs/                 # Common docs
├── deploy/               # Common deployment config
└── docker-compose.yml    # Unified deployment
```

## Environment Variables

### Gateway
| Variable | Description | Default |
|----------|--------------|---------|
| `DATABASE_URL` | PostgreSQL | postgres://... |
| `REDIS_URL` | Redis | redis://... |
| `JWT_SECRET` | JWT Secret | Auto-generated |
| `AUTO_SETUP` | Auto setup | true |

### Orchestrator
| Variable | Description |
|----------|--------------|
| `TOPGO_GATEWAY_URL` | Gateway API URL |
| `TOPGO_GATEWAY_API_KEY` | Gateway Admin Key |
| `MAIL_PROVIDER` | Mail service config |

## Terminology

| Old Term | New Term |
|----------|----------|
| Account | Resource Instance |
| Subscription | Resource Package |
| Quota | Available Usage |
| Rotation | Resource Scheduling |
| Carpool | Resource Pool |

## Documentation

- [GEO Smart Routing Architecture](TOPGO_GEO_ARCHITECTURE.md)
- [Gateway Deployment Guide](backend/deploy/README.md)
- [Orchestrator Configuration](orchestrator/docs/configuration.md)

## License

GNU Lesser General Public License v3.0 (LGPL-3.0)

---

**TOPGO Platform** - Your Enterprise AI Resource Management Solution