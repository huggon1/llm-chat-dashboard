# LLM Chat Dashboard

LLM Chat Dashboard is a local-first toolkit for capturing ChatGPT conversations and exploring them in a web dashboard.

It combines three parts:

- A Chrome extension that watches `chatgpt.com` conversations and sends captured turns to a backend
- A Go API server that stores conversations in PostgreSQL and serves stats, search, and detail endpoints
- A React dashboard for browsing conversations, usage trends, and model distribution

## Architecture

```text
ChatGPT in browser
  -> Chrome extension
  -> Go backend API
  -> PostgreSQL
  -> React dashboard
```

### Main directories

- `backend/`: Go service, SQL migrations, sqlc-generated queries, REST API
- `frontend/`: Vite + React dashboard UI
- `extension/`: Chrome extension for capturing chat turns from `chatgpt.com`
- `docker-compose.yml`: local PostgreSQL service
- `Makefile`: common dev and build commands

## Current capabilities

- Capture ChatGPT conversation turns from the browser
- Buffer and batch-send captured messages to the backend
- Persist conversations and messages into PostgreSQL
- View dashboard metrics such as total conversations, messages, platforms, usage over time, and model distribution
- Browse paginated conversation lists
- Search conversations by keyword
- Open a conversation detail view with message history
- Inspect extension capture logs from the popup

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
- Chrome or a Chromium-based browser for loading the extension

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

### Quick start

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

6. Load the extension in Chrome:

- Open `chrome://extensions`
- Enable Developer Mode
- Click `Load unpacked`
- Select the `D:\llm_dashboard\extension` folder

7. Open ChatGPT and the dashboard:

- Visit `https://chatgpt.com/`
- Visit `http://localhost:5173`
- In the extension popup, confirm the backend URL is `http://localhost:8080`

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

- `GET /api/health`: backend health check
- `POST /api/capture`: ingest a captured conversation payload
- `GET /api/conversations?page=1&per_page=20`: paginated conversations
- `GET /api/conversations/{id}`: conversation detail
- `GET /api/search?q=keyword&page=1&per_page=20`: full-text style search entrypoint
- `GET /api/stats/overview`: summary counters and date range
- `GET /api/stats/usage?from=YYYY-MM-DD&to=YYYY-MM-DD`: usage trend data
- `GET /api/stats/models`: model distribution

## Frontend and extension behavior

- The frontend uses a Vite dev proxy, so requests to `/api` are forwarded to `http://localhost:8080`
- The extension defaults to sending data to `http://localhost:8080`
- The extension popup links to the dashboard by replacing backend port `8080` with frontend port `5173`
- The backend CORS policy allows the local frontend, local localhost origins, and `chrome-extension://` origins

## Notes and current limitations

- The extension is currently scoped to `https://chatgpt.com/*`
- The repo still includes `.claude/` workspace files in version control; decide later whether they should remain tracked
- Root-level `make db-migrate` expects `goose` to be installed on the host
- `frontend/README.md` is still the default Vite template and can be cleaned up later

## Suggested next improvements

- Add a root `.env.example`
- Replace the default frontend README with project-specific notes
- Add screenshots or a short demo GIF
- Add automated tests for backend handlers and frontend data flows
