# 📊 Go Status Page — Real-Time System Status & Incident Management

A lightweight **real-time system status page** written entirely in Go.  
Service health, incidents, and overall system status are streamed instantly to all connected clients using **Server-Sent Events (SSE)** — no WebSockets, no databases, no external services.

![Go](https://img.shields.io/badge/Go-1.21-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![SSE](https://img.shields.io/badge/Server--Sent_Events-Real--Time-blue?style=for-the-badge)
![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-CDN-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![Render](https://img.shields.io/badge/Render-Deployed-46E3B7?style=for-the-badge&logo=render&logoColor=white)

This project demonstrates how to build a **production-style status page** in Go using only the standard library.  
All services, incidents, and viewer connections are **managed fully in-memory** and synchronized across clients in real time.

---

## 🚀 Features

- Real-time service health updates via Server-Sent Events (SSE)
- Automatic overall system status calculation
- Incident creation, updates, and resolution workflow
- Service impact propagation from incidents
- Live incident timeline with updates
- Active and past incidents view (last 7 days)
- Admin panel for managing services and incidents
- Live viewer counter
- Toast notifications for status changes
- Modern responsive Tailwind CSS UI
- Thread-safe in-memory state management
- Zero external Go dependencies
- No database, no message broker, no frameworks

---

## 🧱 Tech Stack

- **Go 1.21+**
- Standard library only (`net/http`, `sync`, `time`, `encoding/json`)
- **Server-Sent Events (SSE)** for real-time updates
- Tailwind CSS (via CDN)
- Vanilla JavaScript frontend
- In-memory application state

Pure Go backend.  
Pure browser-native frontend.

---

## 📂 Project Structure

```
go-statuspage/
├── main.go            # HTTP server and route wiring
├── handlers.go        # API handlers and SSE endpoint
├── hub.go             # SSE hub and client management
├── models.go          # Domain models and business logic
├── static/
│   └── index.html     # Tailwind UI + vanilla JS
├── render.yaml        # Render deployment configuration
├── go.mod
├── .gitignore
└── README.md
```

Clean separation between backend logic, real-time transport, and frontend presentation.

---

## ▶️ Run Locally

```bash
go run .
```

Open your browser:

```
http://localhost:8080
```

Open multiple tabs or devices — all will stay synchronized in real time.

---

## 🌐 HTTP API

### `GET /`
Serves the status page UI.

### `GET /events`
Server-Sent Events stream providing real-time updates.

**Event types**
- `init`
- `service_update`
- `services`
- `overall_status`
- `incident_created`
- `incident_updated`
- `viewers`

---

### `GET /api/status`
Returns the current full system state.

---

### `POST /api/service/update`
Update a service status.

```json
{
  "service_id": "api",
  "status": "degraded"
}
```

---

### `POST /api/incident/create`
Create a new incident.

```json
{
  "title": "API latency issues",
  "impact": "degraded",
  "service_ids": ["api", "database"],
  "message": "We are investigating increased response times."
}
```

---

### `POST /api/incident/update`
Post an update or resolve an incident.

```json
{
  "incident_id": "20260105123000.000001",
  "status": "resolved",
  "message": "Issue has been fully resolved."
}
```

---

## ⚠️ Note About cURL and Server-Sent Events (SSE)

When using `curl`, output is **buffered by default** and SSE events will not appear immediately.

Use the `-N` flag to disable buffering:

```bash
curl -N http://localhost:8080/events
```

Browsers handle SSE correctly by default via the native `EventSource` API.

---

## 📋 Available Statuses

**Service Status:**
- `operational` — All systems normal
- `degraded` — Performance issues
- `partial_outage` — Some features unavailable
- `major_outage` — Service down
- `maintenance` — Planned maintenance

**Incident Status:**
- `investigating` — Looking into the issue
- `identified` — Root cause found
- `monitoring` — Fix deployed, watching
- `resolved` — Issue closed

---

## 📡 Real-Time Architecture

- Clients connect via browser-native `EventSource`
- Each client receives a live stream of updates
- State is managed centrally in memory
- Updates are broadcast instantly to all clients
- Slow clients are skipped to avoid blocking
- Automatic cleanup on client disconnect
- Fully thread-safe using `sync.RWMutex`

This architecture is ideal for real-time dashboards and monitoring pages.

---

## 🧠 Status & Incident Logic

- Services have explicit health states
- Overall system status reflects the worst service state
- Incidents can affect multiple services
- Incident resolution automatically restores services
- Full incident history is preserved in memory
- All validation and state transitions occur server-side

Clients cannot desynchronize the system state.

---

## ☁️ Deployment (Render)

The project is ready for one-click deployment on **Render** using the included `render.yaml`.

```yaml
services:
  - type: web
    name: go-statuspage
    env: go
    plan: free
    buildCommand: |
      if [ ! -f go.mod ]; then
        go mod init statuspage
      fi
      go mod tidy
      go build -o statuspage .
    startCommand: ./statuspage
```

---

## 💡 Use Cases

- Public system status pages
- Internal service health dashboards
- Incident communication portals
- SaaS uptime reporting
- Learning real-time systems in Go
- Demonstrating SSE as a WebSocket alternative
- Teaching concurrency and state management

---

## 🔮 Ideas for Improvement

- Persistent storage (SQLite / PostgreSQL)
- Authentication for admin actions
- Role-based access control
- Incident comments and subscriptions
- Scheduled maintenance windows
- Metrics and uptime history
- WebSocket transport (optional)
- Docker support
- Horizontal scaling with pub/sub

---

## 🚀 Deploy in Seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
