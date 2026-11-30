# Tasks

## 1. Implementation

- [ ] 1.1 Backend scaffold: backend/go.mod, backend/cmd/server/main.go, backend/internal/config/config.go. Config reads PORT, MONGODB_URI, MONGODB_DB, CORS_ORIGIN, MAX_BODY_BYTES, DEFAULT_PAGE_SIZE, LOG_LEVEL. Missing required values fail fast. main.go sets up slog logging and graceful shutdown on SIGTERM/SIGINT.
- [ ] 1.2 Model and errors: backend/internal/model/user.go (User, status constants, ListQuery, Stats) and backend/internal/apperror/errors.go (ErrNotFound, ErrDuplicateEmail, ErrInvalidID, ErrValidation, ErrUnavailable).
- [ ] 1.3 Repository: backend/internal/repository/user_repository.go defines the interface. mongo_user_repository.go implements it with the official driver.
- [ ] 1.4 Service: backend/internal/service/user_service.go.
- [ ] 1.5 Handlers and middleware: backend/internal/handler/user_handler.go, response.go, router.go, middleware.go.
- [ ] 1.6 Backend tests: service/user_service_test.go, handler/user_handler_test.go (httptest API integration), repository/mongo_user_repository_test.go (env-gated), repository/filter_test.go (regex escaping), and config_test.go.
- [ ] 1.7 Backend packaging: backend/.env.example, backend/Dockerfile (multi-stage, static binary, non-root).
- [ ] 1.8 Frontend scaffold: frontend/package.json, tsconfig.json, vite.config.ts, index.html, src/main.tsx, src/App.tsx, frontend/.env.example (VITE_API_BASE_URL).
- [ ] 1.9 Frontend API layer: src/api/client.ts and src/api/users.ts. They map network and 503 failures to "Unable to reach the server. Please try again later.", and map 409 to the duplicate-email message.
- [ ] 1.10 Frontend components:
- [ ] 1.11 Frontend tests (Vitest + RTL) in src/__tests__/. See the test plan.
- [ ] 1.12 frontend/Dockerfile (build with Node, serve with nginx, with an SPA fallback in nginx.conf), root docker-compose.yml (mongo with a volume and healthcheck, backend, frontend), and root .env.example for Compose variables.
- [ ] 1.13 Update README.md with setup, configuration, running via Compose, API table and test instructions.
