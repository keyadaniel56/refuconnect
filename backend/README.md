# RefuConnect Backend

Go + Gin + Gorm + PostgreSQL API scaffold for RefuConnect.

## Structure

- `cmd/api` - API entrypoint
- `internal/config` - environment/config loading
- `internal/db` - database connection and automigration
- `internal/domain` - domain models/entities
- `internal/http` - handlers, routes, middleware, DTOs
- `pkg` - shared utilities (response, logger)

## Setup

1. Copy env file:
   ```bash
   cp .env.example .env
   ```
2. Ensure PostgreSQL is running and credentials match `.env`.
3. Run API:
   ```bash
   make run
   ```

## Endpoints (scaffold)

- `GET /healthz`
- `GET /readyz`
- `GET /api/v1/meta/bootstrap`
- `POST /api/v1/auth/register` (scaffolded)
- `POST /api/v1/auth/login` (scaffolded)
- `GET /api/v1/me` (scaffolded)
- `GET /api/v1/services`
- `GET /api/v1/services/:id`
- `GET /api/v1/opportunities`
- `GET /api/v1/opportunities/:id`
- `GET /api/v1/education`
- `GET /api/v1/education/:id`

## Notes

- The API currently auto-migrates domain models on startup when DB is available.
- Auth/listing detail endpoints return scaffold responses until services/repositories are implemented.

## Frontend

The API also serves the static frontend from `FRONTEND_DIR` (default `../frontend` when run from `backend/`).
- `GET /` -> `index.html`
- `GET /auth.html`, `/services.html`, etc.
- `GET /assets/*` and `/manifest.webmanifest`

Run from `backend/`:
```bash
make run
```
Then open `http://localhost:8080/`.
