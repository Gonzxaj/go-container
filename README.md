<p align="center">
  <img src="front/public/icon.svg" width="96" height="96" alt="go-container logo" />
</p>

<h1 align="center">go-container</h1>

<p align="center">
  A lightweight, self-hosted dashboard for managing Docker containers, images, networks and volumes — with role-based access, live logs, and an interactive in-browser shell.
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white">
  <img alt="Vue" src="https://img.shields.io/badge/Vue-3.5-4FC08D?logo=vuedotjs&logoColor=white">
  <img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-16-336791?logo=postgresql&logoColor=white">
  <img alt="Docker" src="https://img.shields.io/badge/Docker-Engine%20API-2496ED?logo=docker&logoColor=white">
</p>

---

## Features

- **Containers** — list, inspect, start/stop/restart, delete, live resource stats (CPU, memory, network, block I/O), live-streamed logs, and an interactive shell straight from the browser (over WebSocket).
- **Images** — list and delete.
- **Networks** — list, create, delete.
- **Volumes** — list, create, delete.
- **Users & roles** — JWT auth with three roles (`viewer`, `editor`, `administrator`); admins manage accounts, everyone manages their own.
- **Auto-provisioned admin** — on first boot, if no administrator exists yet, one is generated automatically and its credentials are printed to the backend logs.

## Tech stack

| | |
|---|---|
| **Backend** | Go, [Gin](https://gin-gonic.com/), [GORM](https://gorm.io/), PostgreSQL, JWT auth, [gorilla/websocket](https://github.com/gorilla/websocket) |
| **Frontend** | Vue 3, Vite, Pinia, Vue Router, [Headless UI](https://headlessui.com/v1/vue), [xterm.js](https://xtermjs.org/) |
| **Infra** | Docker & Docker Compose, proxies the host's Docker Engine API via `/var/run/docker.sock` |

## Getting started

**Prerequisites:** Docker and Docker Compose.

```bash
git clone <this-repo>
cd go-container
docker-compose up --build
```

This starts three services:

| Service | URL | Description |
|---|---|---|
| `front` | http://localhost:5173 | Vue dev server (hot reload) |
| `app` | http://localhost:9000 | Go API server |
| `db` | localhost:5433 | PostgreSQL |

### First login

On first boot, the backend checks whether an administrator account already exists. If not, it creates one and prints the generated credentials to its console output:

```bash
docker-compose logs app | grep -A2 "created one"
```

Use those credentials to log in at http://localhost:5173, then create additional users from the **Users** page.

## Roles

| Role | Access |
|---|---|
| `viewer` | Default role for self-registered accounts. Can manage their own profile. |
| `editor` | Same as viewer; intended for future write-scoped permissions. |
| `administrator` | Full access: user management and all Docker resources (containers, images, networks, volumes). |

## Project structure

```
go-container/
├── app/                  # Go backend
│   ├── api/              # HTTP handlers & route registration
│   ├── auth/              # JWT issuing & middleware
│   ├── clients/           # Docker Engine API client
│   ├── database/          # DB connection (GORM)
│   ├── models/            # User model
│   ├── ws/                # WebSocket handlers (logs, shell)
│   └── main.go
├── front/                # Vue 3 frontend
│   ├── src/
│   │   ├── api/           # Axios client + endpoint wrappers
│   │   ├── components/    # AppNav, LogsViewer, ShellTerminal, ConfirmDialog...
│   │   ├── composables/   # useTheme, useConfirm, useSidebar
│   │   ├── stores/        # Pinia auth store
│   │   └── views/         # Route-level pages
│   └── Dockerfile
├── docker-compose.yml
└── API.md                # Full API reference
```

## API documentation

See [`API.md`](API.md) for the full endpoint reference: request/response bodies, auth requirements, pagination, and error shapes.

## Local development (without Docker)

**Backend** — uses [Air](https://github.com/air-verse/air) for hot reload:

```bash
cd app
air
```

**Frontend:**

```bash
cd front
npm install
npm run dev
```

### Environment variables

| Variable | Default | Description |
|---|---|---|
| `SECRET_KEY` | `default_secret_key` | JWT signing secret — **change this in production** |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | PostgreSQL user |
| `DB_PASSWORD` | `postgres` | PostgreSQL password |
| `DB_NAME` | `go_container` | PostgreSQL database name |
| `DOCKER_SOCKET_PATH` | `/var/run/docker.sock` | Path to the Docker Engine socket |
| `CORS_ALLOWED_ORIGIN` | `http://localhost:5173` | Allowed CORS origin for the API |
