# Gem Movies

A film and TV series award aggregator built with Go and React. It crawls Douban award pages and movie details via a persistent background task queue, with multi-dimensional filtering by award, year, genre tags, and rating.

## Screenshots

| Movies & Series | Movie Detail | Awards & Editions |
| :---: | :---: | :---: |
| ![Movies & Series](docs/screenshots/movies.jpg) | ![Movie Detail](docs/screenshots/detail.jpg) | ![Awards & Editions](docs/screenshots/awards.jpg) |

## Tech Stack

- **Backend**: Go, Gin, GORM, SQLite, `goquery`
- **Frontend**: React, Vite, Tailwind CSS, DaisyUI, TanStack Query, React Router, Lucide Icons
- **Dev**: Air (Go hot reload) + Vite HMR

## Structure

```text
cmd/server/             # Entrypoint & graceful shutdown
internal/
├── app/                # Dependency wiring & route setup
├── infra/              # config, sqlite, httpx (image proxy), awards.json
└── domain/
    ├── award/          # Awards, editions, nominations
    ├── movie/          # Movies/series & paginated filtering
    ├── task/           # Generic persistent task queue (parent_id, JSON payload/result)
    ├── crawler/        # Douban parsers & task handlers
    └── setting/        # Runtime settings (Douban cookie)
web/src/
├── api/                # API client
├── components/         # Shared UI components
└── features/           # movies, awards, tasks, settings
```

## Quick Start

```bash
# Install tools & dependencies
yarn --cwd web install
go install github.com/air-verse/air@latest

# Start backend (:8080) & frontend (:5173) with hot reload
make dev

# Test & build
go test ./...
yarn --cwd web build
```

> To reduce Douban `429` rate limits, set your cookie in the **Settings** page (`/settings`), or pass `DOUBAN_COOKIE="..." make dev`.

## API Overview

| Group | Endpoints |
| :--- | :--- |
| Health | `GET /healthz` |
| Movies | `GET /api/v1/movies` (`page`, `page_size`, `media_type`, `year`, `award`, `tags`, `q`, `sort`) |
| Awards | `GET / POST /api/v1/awards`, `DELETE /api/v1/awards/:id`, `GET /api/v1/awards/:id/editions` |
| Tasks | `GET /api/v1/tasks` (`task_type`, `state`, `award_name`, `parent_id`, `top_level`), `GET /api/v1/tasks/:id`, `POST /api/v1/tasks/:id/retry` |
| Crawler | `POST /api/v1/tasks/crawl`, `POST /api/v1/tasks/sync`, `POST /api/v1/tasks/enrich/:movie_id` |
| Settings | `GET / PUT /api/v1/settings/douban-cookie` |
| Proxy | `GET /api/v1/proxy/image?url=...` |
