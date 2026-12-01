# User Management

Full-stack user management app: React + TypeScript frontend, Go REST backend (Handler → Service → Repository) and MongoDB.

## Run with Docker Compose

```
cp .env.example .env   # optional, defaults work
docker compose up --build
```

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080 (`/healthz` for health)
- MongoDB runs as the `mongo` service with a persistent volume.

## Configuration (environment variables)

Backend (`backend/.env.example`): `PORT`, `MONGODB_URI` (required), `MONGODB_DB` (required), `CORS_ORIGIN` (required, single allowed origin), `MAX_BODY_BYTES`, `DEFAULT_PAGE_SIZE`, `LOG_LEVEL`.

Frontend (`frontend/.env.example`): `VITE_API_BASE_URL` (baked in at build time).

Compose (`.env.example`): values forwarded to the services above.

## Local development without Docker

```
# backend (needs a reachable MongoDB)
cd backend && export $(grep -v '^#' .env.example | xargs) && go run ./cmd/server
# frontend
cd frontend && npm install && npm run dev
```

## API

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/users` | Create a user |
| GET | `/api/v1/users?search=&status=&page=&pageSize=` | List with search, status filter, pagination |
| GET | `/api/v1/users/export?search=&status=` | Download matching users as `users.csv` (no paging) |
| GET | `/api/v1/users/stats` | Dashboard counts (total, active, inactive) |
| GET | `/api/v1/users/{id}` | User details |
| PUT | `/api/v1/users/{id}` | Update a user |
| PATCH | `/api/v1/users/{id}/status` | Body `{"status":"ACTIVE"|"INACTIVE"}` |
| DELETE | `/api/v1/users/{id}` | Permanently delete |

Responses: `{"success":true,"data":...}` or `{"success":false,"error":{"code","message","fields"}}`. Status codes: 200, 201, 400, 404, 409, 413, 500, 503.

## Tests

```
cd backend && go test ./...
cd frontend && npm install && npx vitest run
```

Repository tests against a real MongoDB run only when `MONGODB_URI` is set, e.g. `MONGODB_URI=mongodb://localhost:27017 go test ./internal/repository`. They create and drop a throwaway database.
