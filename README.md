# LLM Chat Dashboard

Capture and analyze conversations from ChatGPT, Claude, and Gemini with a local-first browser extension, Go API, PostgreSQL store, and React dashboard.

![Dashboard overview](docs/images/readme-dashboard-overview.png)

`Chrome Extension` `Local-first` `Go + React` `PostgreSQL` `ChatGPT / Claude / Gemini`

## Why it matters

- Keep your LLM chat history searchable instead of buried in browser tabs.
- Compare activity across platforms, models, time windows, and recurring topics.
- Turn captured usage into saved reports with evidence threads and exportable markdown.

## What it does

- Captures conversations from `chatgpt.com`, `claude.ai`, and `gemini.google.com`
- Stores normalized conversations and messages in PostgreSQL
- Shows dashboard metrics for activity, platforms, models, and keywords
- Browses conversation history with filters and detail views
- Searches titles and message bodies
- Generates persisted weekly or monthly reports from the captured data
- Exposes a lightweight local API for health, capture, conversation, stats, and reports

## Product tour

### Conversation browser

Inspect recent threads across platforms with readable titles, models, timestamps, and message counts.

![Conversation browser](docs/images/readme-conversations.png)

### Conversation detail and search-ready content

Conversation detail keeps full message history available after capture. The search page supports title and message-content queries such as `pricing`, `api`, and `migration`.

![Conversation detail](docs/images/readme-search-detail.png)

### Activity reports

Generate saved reports from live conversation data, compare against the previous window, and keep evidence threads attached to each run.

![Reports page](docs/images/readme-reports.png)

### Extension popup

The extension popup shows backend connectivity, queue health, and recent capture log entries.

![Extension popup](docs/images/readme-extension-popup.png)

## How it works

```text
ChatGPT / Claude / Gemini in browser
  -> Chrome extension capture
  -> Go backend API
  -> PostgreSQL
  -> React dashboard and reports UI
```

## Quick start

### Prerequisites

- Go 1.22+
- Node.js 20+
- npm
- PostgreSQL 16
- Chrome or another Chromium-based browser

### Default local ports

- Backend API: `http://localhost:8080`
- Frontend dashboard: `http://localhost:5173`
- PostgreSQL: `localhost:5432`

### Backend defaults

Local development works without a `.env` file.

- `PORT=8080`
- `DATABASE_URL=postgres://llm_dashboard:devpassword@localhost:5432/llm_dashboard?sslmode=disable`
- `CORS_ORIGINS=http://localhost:5173`

### Fastest demo path

1. Start PostgreSQL.

```bash
docker compose up -d postgres
```

2. Run database migrations.

```bash
cd backend
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir internal/database/migrations postgres "postgres://llm_dashboard:devpassword@localhost:5432/llm_dashboard?sslmode=disable" up
```

3. Seed demo conversations and demo reports.

```bash
make demo-seed
```

4. Start the backend.

```bash
make dev-backend
```

5. Start the frontend.

```bash
make dev-frontend
```

6. Build and load the extension.

```bash
cd extension
npm install
npm run build
```

Then in Chrome:

- Open `chrome://extensions`
- Enable `Developer mode`
- Click `Load unpacked`
- Select the `D:\llm_dashboard\extension` folder

7. Open the apps.

- Dashboard: `http://localhost:5173`
- Backend health: `http://localhost:8080/api/health`
- LLM apps: `https://chatgpt.com/`, `https://claude.ai/`, `https://gemini.google.com/`

## Demo data

The repo includes a repeatable demo-data command for screenshots and local evaluation.

```bash
make demo-seed
```

What it does:

- Removes previously generated demo conversations with the `demo-` external ID prefix
- Inserts synthetic multi-platform conversation data covering the last 30 days
- Generates two saved reports and tags them with `[Demo]`
- Keeps message content synthetic, consistent, and safe for screenshots
- Focuses the demo model mix on recent families such as `gpt-5.4`, `gpt-5.2`, `claude-sonnet-4.6`, `claude-opus-4.6`, `gemini-3-pro`, and `gemini-2.5-pro`

Useful demo queries:

- `pricing`
- `api`
- `migration`
- `signaldeck`

## Useful commands

From the repo root:

```bash
make db-up
make db-down
make db-migrate
make demo-seed
make dev-backend
make dev-frontend
make dev-extension
make build-backend
make build-frontend
make build-extension
make sqlc
```

## Repo structure

- `backend/`: Go service, SQL migrations, sqlc queries, REST API, demo seed command
- `frontend/`: Vite + React dashboard UI
- `extension/`: Chrome extension for capture and delivery
- `docs/images/`: README screenshots
- `docker-compose.yml`: local PostgreSQL service
- `Makefile`: common dev and build commands

## Tech stack

- Backend: Go 1.22, Chi, pgx, sqlc
- Frontend: React 19, TypeScript, Vite, Tailwind CSS, Recharts
- Extension: Manifest V3, TypeScript, esbuild
- Database: PostgreSQL 16

## API overview

Base path: `/api`

- `GET /api/health`
- `POST /api/capture`
- `GET /api/conversations?page=1&per_page=20`
- `GET /api/conversations/{id}`
- `GET /api/search?q=keyword&page=1&per_page=20`
- `GET /api/stats/overview`
- `GET /api/stats/usage?from=YYYY-MM-DD&to=YYYY-MM-DD`
- `GET /api/stats/models`
- `GET /api/stats/platforms`
- `GET /api/stats/activity-hours`
- `GET /api/stats/keywords`
- `GET /api/stats/highlights`
- `GET /api/reports`
- `POST /api/reports/generate`
- `GET /api/reports/{id}/markdown`

## Development notes

- The frontend uses a Vite dev proxy, so `/api` requests go to `http://localhost:8080`
- The extension defaults to `http://localhost:8080`
- The popup dashboard link is derived from backend port `8080` to frontend port `5173`
- The backend CORS policy allows local frontend origins and `chrome-extension://` origins

## Current limitations

- The extension currently targets Chromium-compatible browsers
- The default setup is optimized for local development, not hosted deployment
- Demo seed data is synthetic and intended for local screenshots and evaluation

## Next improvements

- Add a root `.env.example`
- Replace manual migration setup with a single bootstrap command
- Add automated UI checks for README screenshot generation
- Add automated tests around report-generation flows and frontend data states
