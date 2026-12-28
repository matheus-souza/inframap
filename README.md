<a id="readme-top"></a>

<!-- PROJECT BANNER -->
<p align="center">
  <img src="docs/design-system/banner.svg" alt="InfraMap Banner" width="100%">
</p>

<!-- PROJECT LOGO & BADGES -->
<br />
<div align="center">
  <p align="center">
    Homelab infrastructure management: automated discovery, topology mapping and a versioned inventory.
    <br />
    <a href="docs/DEVELOPMENT.md"><strong>Developer Guide »</strong></a>
    &middot;
    <a href="docs/DEPLOYMENT.md"><strong>Deployment Guide »</strong></a>
    &middot;
    <a href="docs/RELEASE.md"><strong>Release Guide »</strong></a>
    <br />
    <br />
    <a href="https://github.com/matheus-souza/inframap/issues/new?labels=bug">Report Bug</a>
    &middot;
    <a href="https://github.com/matheus-souza/inframap/issues/new?labels=enhancement">Request Feature</a>
  </p>
  <br />
  <img src="https://img.shields.io/badge/Go-1.26+-bd93f9?style=flat-square&logo=go&logoColor=white" alt="Go Version">
  <img src="https://img.shields.io/badge/PostgreSQL-17-8be9fd?style=flat-square&logo=postgresql&logoColor=1e1f29" alt="PostgreSQL Version">
  <img src="https://img.shields.io/badge/Compose_Multiplatform-WASM-bd93f9?style=flat-square&logo=kotlin&logoColor=white" alt="Kotlin Compose Multiplatform">
  <img src="https://img.shields.io/badge/Container-ghcr.io%2Fmatheus--souza%2Finframap-50fa7b?style=flat-square&logo=docker&logoColor=white" alt="GHCR Container">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache_2.0-50fa7b?style=flat-square" alt="Apache 2.0 License"></a>
</div>

<!-- TABLE OF CONTENTS -->
<details>
  <summary>Table of Contents</summary>
  <ol>
    <li>
      <a href="#about-the-project">About The Project</a>
      <ul>
        <li><a href="#built-with">Built With</a></li>
        <li><a href="#core-principles">Core Principles</a></li>
      </ul>
    </li>
    <li>
      <a href="#documentation">Documentation</a>
      <ul>
        <li><a href="docs/DEVELOPMENT.md">Developer Setup & Workflow</a></li>
        <li><a href="docs/DEPLOYMENT.md">Homelab Deployment Guide</a></li>
        <li><a href="docs/RELEASE.md">Release & Versioning Process</a></li>
      </ul>
    </li>
    <li>
      <a href="#getting-started">Getting Started</a>
      <ul>
        <li><a href="#prerequisites">Prerequisites</a></li>
        <li><a href="#installation">Installation</a></li>
      </ul>
    </li>
    <li><a href="#auto-updates--zero-data-loss">Auto-Updates & Zero Data Loss</a></li>
    <li><a href="#architecture-and-rfcs">Architecture and RFCs</a></li>
    <li><a href="#roadmap">Roadmap</a></li>
    <li><a href="#license">License</a></li>
  </ol>
</details>

<!-- ABOUT THE PROJECT -->
## About The Project

| | |
|---|---|
| **Problem** | A homelab spreads across Proxmox VE, Docker, UniFi and SNMP devices. The inventory lives in someone's head or in a spreadsheet that is out of date. |
| **Solution** | One self-hosted binary that discovers devices and services, draws the topology and keeps every change in a versioned, auditable inventory. |
| **Status** | Work in progress. Release candidates (`v1.0.0-rc`) are published as container images on GHCR. |

InfraMap is an open-source, homelab-first infrastructure management system. It reconciles the state of your network with providers such as Proxmox VE, Docker Engine, UniFi and SNMP, and never hard-deletes data.

### Core Principles

* **Self-Contained Single Binary (Portainer-Style):** The WASM frontend is embedded directly into the Go backend binary (`embed.FS`). A single process/container serves both the REST/SSE API and the UI.
* **Zero Data Loss:** Hard deletions are strictly prohibited. Everything is soft-deleted, versioned, and fully auditable.
* **Automated Startup Migrations:** On container update or restart, pending Goose database migrations execute automatically inside isolated database transactions before serving traffic.
* **Resilient Integrations:** All external integrations run in isolated contexts with circuit breakers and strict 30-second timeouts. A failing provider will never crash the core engine.

### Built With

* **Backend:** [Go](https://go.dev/) (1.26+)
* **Database:** [PostgreSQL 17](https://www.postgresql.org/) (pgx & sqlc for type-safe queries)
* **Migrations:** [Goose](https://github.com/pressly/goose) (Automated startup migrations)
* **Frontend:** [Kotlin Compose Multiplatform (WASM)](https://www.jetbrains.com/lp/compose-multiplatform/) embedded via Go `embed.FS`

<!-- DOCUMENTATION -->
## Documentation

- 🛠️ **[Developer Guide](docs/DEVELOPMENT.md)**: Setup instructions, local hot-reload, quality gates, and code generation.
- 🚀 **[Homelab Deployment Guide](docs/DEPLOYMENT.md)**: Docker Compose setup, 32-byte master key generation, Watchtower auto-updates, TLS reverse proxy, and backups.
- 📦 **[Release Process Guide](docs/RELEASE.md)**: Semantic versioning policy (`make release VERSION=v0.1.0`), multi-arch container image publishing, and rollback instructions.

<!-- GETTING STARTED -->
## Getting Started

InfraMap is fully self-contained. A single command spins up the database, automatically applies migrations, and launches the unified backend and embedded frontend.

### Prerequisites

* [Docker & Docker Compose](https://www.docker.com/)
* [Go 1.26+](https://go.dev/dl/)
* Make

### Installation

1. Clone the repo:
   ```sh
   git clone https://github.com/matheus-souza/inframap.git
   cd inframap
   ```

2. Run the single self-contained development environment:
   ```sh
   make dev
   ```

3. Open `http://localhost:8055` in your browser (configurable via `INFRAMAP_PORT`).

For detailed local development instructions, see [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md). For production homelab deployment, see [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

<!-- AUTO-UPDATES & ZERO DATA LOSS -->
## Auto-Updates & Zero Data Loss

InfraMap is designed for zero-friction homelab maintenance. Pin a version with `INFRAMAP_TAG` and run `docker compose pull`, or follow stable releases on the `:latest` tag with auto-updater agents like **Watchtower** (`:latest` never moves for release candidates — see [Image Tags](docs/DEPLOYMENT.md#image-tags)):

* **Automatic Schema Upgrades:** Upon container restart with a newer version, InfraMap automatically executes any pending Goose database migrations before opening network ports.
* **Transaction Safety & Rollbacks:** Every migration runs inside a PostgreSQL transaction. If a migration fails, the transaction rolls back cleanly, preventing data corruption and keeping your existing database intact.
* **Backward Compatibility:** Database schema changes strictly follow additive (Expand-Contract) patterns. Updates will never drop data or break historical records.

<!-- ARCHITECTURE AND RFCS -->
## Architecture and RFCs

Every major architectural decision, data model, and API contract is extensively documented in our RFCs and Domain Context:

* [CONTEXT.md](CONTEXT.md) — Domain Glossary, engineering guidelines and the **complete index of RFCs and ADRs** with their status
* [ADR-001: Architectural Decisions](docs/adr/ADR-001-architectural-decisions.md) — Log of foundational backend decisions
* [RFC-001: Technology Stack](docs/RFC-001-technology-stack.md)
* [RFC-002: Development Workflow](docs/RFC-002-development-workflow.md)
* [RFC-003: Quality Gates](docs/RFC-003-quality-gates.md)
* [RFC-004: Security Policy](docs/RFC-004-security-policy.md)
* [RFC-005: Architecture](docs/RFC-005-architecture.md)
* [RFC-006: Data Model](docs/RFC-006-data-model.md)
* [RFC-018: Discovery Engine](docs/RFC-018-discovery-engine.md) (supersedes RFC-007 and RFC-016)
* [RFC-008: API Specification](docs/RFC-008-api-specification.md)
* [RFC-009: Integration SDK & Event Bus](docs/RFC-009-integration-sdk-event-bus.md)
* [RFC-010: Repository Scaffolding](docs/RFC-010-repository-scaffolding.md)

*The core specifications above are a starting point; see the index in [CONTEXT.md](CONTEXT.md) for every RFC and ADR.*

<!-- ROADMAP -->
## Roadmap

See the [ROADMAP.md](ROADMAP.md) file for a complete list of upcoming features, modules, and integrations.

<!-- LICENSE -->
## License

Distributed under the **Apache License 2.0**. See [`LICENSE`](LICENSE) for more information.

<p align="right">(<a href="#readme-top">back to top</a>)</p>
