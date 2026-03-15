# LLM Chat Dashboard

LLM Chat Dashboard is a local-first toolkit for capturing ChatGPT, Claude, and Gemini conversations from the official web apps and exploring them in a web dashboard.

It now runs on a plugin-first pipeline:

- Browser extension captures network events from the official sites and sends them to the backend
- Go backend stores raw capture events, normalizes them, and serves stats, search, and detail endpoints
- React dashboard renders conversations, usage trends, and model/platform breakdowns

## Architecture

```text
Official LLM web apps
  -> Browser extension
  -> POST /api/capture/raw
  -> raw capture ingest
  -> normalizer
  -> PostgreSQL
  -> React dashboard
```

Raw events are persisted in `capture_sessions` / `capture_events` before they are normalized into canonical `conversations` / `messages`.

## Main directories

- `backend/`: Go API server, SQL migrations, sqlc-generated queries, ingest/normalize pipeline
- `frontend/`: Vite + React dashboard UI
- `extension/`: Manifest V3 capture extension
- `docker-compose.yml`: local PostgreSQL service
- `Makefile`: common dev and build commands

## Current capabilities

- Capture ChatGPT, Claude, and Gemini activity while using the official web apps in a normal browser profile
- Intercept `fetch` / `XHR` traffic in the page main world with a unified raw protocol
- Keep low-frequency DOM snapshots as fallback and reconciliation only
- Persist raw capture events before normalizing them into canonical conversations/messages
- Buffer and retry extension deliveries when the backend is offline
- Browse paginated conversations, detail views, search, and stats in the dashboard

## Tech stack

- Backend: Go 1.22, Chi, pgx, sqlc
- Frontend: React 19, TypeScript, Vite, Tailwind CSS, Recharts
- Extension: Manifest V3, TypeScript, esbuild
- Database: PostgreSQL 16

## Local development

### Prerequisites

- Go 1.22+
- Node.js 20+
- npm
- Docker Desktop or another local Docker runtime
- Chrome or Edge with extension developer mode enabled

### Default local ports

- Backend API: `http://localhost:8080`
- Frontend dashboard: `http://localhost:5173`
- PostgreSQL: `localhost:5432`

### Backend environment

The backend runs with sensible defaults and does not require a `.env` file for local development.

Default values:

- `PORT=8080`
- `DATABASE_URL=postgres://llm_dashboard:devpassword@localhost:5432/llm_dashboard?sslmode=disable`
- `CORS_ORIGINS=http://localhost:5173`

## Quick start

1. Start PostgreSQL:

```bash
docker compose up -d postgres
```

2. Run database migrations:

```bash
cd backend
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir internal/database/migrations postgres "postgres://llm_dashboard:devpassword@localhost:5432/llm_dashboard?sslmode=disable" up
```

3. Start the backend:

```bash
cd backend
go run ./cmd/server
```

4. Start the frontend:

```bash
cd frontend
npm install
npm run dev
```

5. Build the extension:

```bash
cd extension
npm install
npm run build
```

6. Load the extension in Chrome or Edge:

- Open `chrome://extensions`
- Enable Developer Mode
- Click `Load unpacked`
- Select the `D:\llm_dashboard\extension` folder

7. Open a supported app and the dashboard:

- Visit `https://chatgpt.com/`, `https://claude.ai/`, or `https://gemini.google.com/`
- Visit `http://localhost:5173`
- Confirm the extension backend URL is `http://localhost:8080`

## Useful commands

From the repo root:

```bash
make db-up
make db-down
make db-migrate
make dev-backend
make dev-frontend
make dev-extension
make build-backend
make build-frontend
make build-extension
make sqlc
```

## API overview

Base path: `/api`

- `GET /api/health`: backend health check plus ingest parse-status summary
- `POST /api/capture`: legacy compatibility endpoint for canonical capture payloads
- `POST /api/capture/raw`: official extension raw-capture endpoint
- `POST /api/ingest/events`: internal/raw ingest endpoint for batch envelopes
- `GET /api/conversations?page=1&per_page=20`: paginated conversations
- `GET /api/conversations/{id}`: conversation detail
- `GET /api/search?q=keyword&page=1&per_page=20`: search entrypoint
- `GET /api/stats/overview`: summary counters and date range
- `GET /api/stats/usage?from=YYYY-MM-DD&to=YYYY-MM-DD`: usage trend data
- `GET /api/stats/models`: model distribution

## Runtime notes

- The frontend uses a Vite dev proxy, so requests to `/api` are forwarded to `http://localhost:8080`
- The extension defaults to sending data to `http://localhost:8080/api/capture/raw`
- The backend CORS policy allows the local frontend, localhost origins, and `chrome-extension://` origins
- ChatGPT, Claude, and Gemini all use the same extension network capture path; DOM snapshots are fallback only

## Current limitations

- Claude and Gemini network parsing is still heuristic, so DOM fallback remains enabled as a safety net
- Root-level `make db-migrate` expects `goose` to be installed on the host
- `frontend/README.md` is still the default Vite template and can be cleaned up later
