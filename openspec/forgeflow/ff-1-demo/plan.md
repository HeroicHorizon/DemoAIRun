# Approved plan (version 1)

- Repository: `HeroicHorizon/DemoAIRun`, base branch `main` at `1d055f8dcba5572b9a802d35dd1c8fd772663db8`
- Plan SHA-256: `1e95d81214d7e0e3c4c1fb8b740e5f4a1945671f013d25ac174b7aba43b089cb` (of the plan as approved; @​-mentions below are neutralised)
- Approval record: https://github.com/HeroicHorizon/DemoAIRun/issues/1#issuecomment-7280619938

---

## Summary
Build a greenfield User Management app in an otherwise empty repo. It has three parts:
- A Go REST backend (`backend/`) with a Handler → Service → Repository layering and the official MongoDB driver.
- A React + TypeScript frontend (`frontend/`) built with Vite.
- A Docker Compose setup that runs frontend, backend and MongoDB.

The backend covers CRUD, status change, search, filter, server-side pagination and dashboard stats. The frontend has a dashboard, a list page, add/edit forms, a details view, a delete confirmation dialog and notifications. All configuration comes from environment variables.

## Acceptance criteria
All criteria in the request apply unchanged. They are grouped here for tracking:
- **Compose and connectivity:** Compose brings up all three services. The frontend reaches the backend. The backend connects to MongoDB.
- **Create:** a valid user is persisted. A duplicate email returns 409 and the form shows "A user with this email already exists.". Missing fields or an invalid email return a validation error with no record created.
- **Read:**
  - The list shows all matching users.
  - Get by ID returns the user.
  - A malformed ID returns 400.
  - An unknown ID returns 404.
- **Update:** changes persist, `updatedAt` is refreshed, and an email that belongs to another user returns 409.
- **Status:** `ACTIVE` and `INACTIVE` toggles persist. An unsupported value returns 400.
- **Delete:** after confirmation the document is removed. Cancelling sends no request. An unknown ID returns 404.
- **List behaviour:**
  - Search covers first name, last name and email.
  - The status filter works.
  - Pagination is server-side.
  - An empty result shows zero data rows and "No users found."
- **Dashboard:** total, active and inactive counts match the database and refresh after every mutation.
- **Errors and context:**
  - With MongoDB down, the API returns 503 with no stack trace, connection string or host name.
  - The frontend shows "Unable to reach the server. Please try again later."
  - Context cancellation reaches database calls.
- **Tests and configuration:** backend unit tests and frontend component tests exist and pass. There are no hardcoded secrets or connection details.

## Facts and assumptions
- [fact] The repo contains only `README.md`, `.github/ISSUE_TEMPLATE/config.yml` and `.github/ISSUE_TEMPLATE/forgeflow-request.yml`. There is no existing code, so no toolchain versions are pinned.
- [fact] The container has node 22.23.5, npm 10.9.9, git 2.39.5 and go 1.27.3. It runs linux/arm64 without root, and no Docker or MongoDB is mentioned.
- [assumption] Docker and Compose are unavailable in the container. Compose files are written but cannot be run here.
- [assumption] No MongoDB instance is available here. Repository tests use a `MONGODB_URI`-gated integration test that skips when it is unset.
- [assumption] Backend router: Go 1.22+ `net/http` `ServeMux` with method and path patterns, so there is no third-party router.
- [assumption] Backend module path is `forgeflow/usermgmt`. The driver is `go.mongodb.org/mongo-driver/v2`, and the Go directive is set to 1.22 or higher.
- [assumption] Frontend: Vite + React 18 + TypeScript, tested with Vitest and React Testing Library, with `react-router-dom` for routing.
- [assumption] The dashboard stats endpoint is `GET /api/v1/users/stats`. The brief lists no endpoint for it, so this is additive. It is registered before `/users/{id}`.
- [assumption] List response is `{success,data:{items,page,pageSize,total}}`. Errors are `{success:false,error:{code,message}}`. Default page size is 10, max 100, and it is configurable via env.
- [assumption] Phone is optional. Required fields are firstName, lastName, email, department and designation. The brief doesn't say which fields are mandatory.
- [assumption] Backend API integration tests use `httptest` against the real router and service, with an in-memory fake repository. Real-Mongo tests are env-gated.

## Open questions
None blocking. The assumptions above are reasonable defaults.

## Tasks
1. Backend scaffold: `backend/go.mod`, `backend/cmd/server/main.go`, `backend/internal/config/config.go`. Config reads `PORT`, `MONGODB_URI`, `MONGODB_DB`, `CORS_ORIGIN`, `MAX_BODY_BYTES`, `DEFAULT_PAGE_SIZE`, `LOG_LEVEL`. Missing required values fail fast. `main.go` sets up `slog` logging and graceful shutdown on SIGTERM/SIGINT.
2. Model and errors: `backend/internal/model/user.go` (User, status constants, ListQuery, Stats) and `backend/internal/apperror/errors.go` (ErrNotFound, ErrDuplicateEmail, ErrInvalidID, ErrValidation, ErrUnavailable).
3. Repository: `backend/internal/repository/user_repository.go` defines the interface. `mongo_user_repository.go` implements it with the official driver.
   - Creates the unique email index at startup.
   - Builds filters with BSON, using `regexp.QuoteMeta` and a case-insensitive `$regex` for search.
   - Applies skip/limit and a sort.
   - Maps duplicate-key errors to `ErrDuplicateEmail`.
   - Maps server-selection, network and timeout errors to `ErrUnavailable`.
   - Passes `ctx` to every call.
   - Provides a stats count method.
4. Service: `backend/internal/service/user_service.go`.
   - Validates and normalizes input: trims, lowercases the email, checks the email format, and checks status and length limits.
   - Parses the ObjectID.
   - Sets timestamps; update refreshes `updatedAt`.
   - Clamps pagination values.
5. Handlers and middleware: `backend/internal/handler/user_handler.go`, `response.go`, `router.go`, `middleware.go`.
   - Six endpoints plus `/stats` and `/healthz`.
   - Handlers read the body through `http.MaxBytesReader` and `DisallowUnknownFields`.
   - Central error mapper: 400, 404, 409, 413, 503, and a generic 500 with no internals.
   - Middleware for CORS (single configured origin), request logging and panic recovery.
6. Backend tests: `service/user_service_test.go`, `handler/user_handler_test.go` (httptest API integration), `repository/mongo_user_repository_test.go` (env-gated), `repository/filter_test.go` (regex escaping), and `config_test.go`.
7. Backend packaging: `backend/.env.example`, `backend/Dockerfile` (multi-stage, static binary, non-root).
8. Frontend scaffold: `frontend/package.json`, `tsconfig.json`, `vite.config.ts`, `index.html`, `src/main.tsx`, `src/App.tsx`, `frontend/.env.example` (`VITE_API_BASE_URL`).
9. Frontend API layer: `src/api/client.ts` and `src/api/users.ts`. They map network and 503 failures to "Unable to reach the server. Please try again later.", and map 409 to the duplicate-email message.
10. Frontend components:
    - `pages/Dashboard.tsx`
    - `pages/UserList.tsx`: search, status filter, pagination, row actions and the "No users found." row.
    - `pages/UserForm.tsx` (add and edit, client-side validation)
    - `pages/UserDetails.tsx`
    - `components/ConfirmDialog.tsx`
    - `components/Notifications.tsx`
    - responsive `styles.css`
11. Frontend tests (Vitest + RTL) in `src/__tests__/`. See the test plan.
12. `frontend/Dockerfile` (build with Node, serve with nginx, with an SPA fallback in `nginx.conf`), root `docker-compose.yml` (mongo with a volume and healthcheck, backend, frontend), and root `.env.example` for Compose variables.
13. Update `README.md` with setup, configuration, running via Compose, API table and test instructions.

## Diagram
```mermaid
flowchart LR
  B[Browser: React SPA] -->|REST JSON| H[Handler]
  H --> S[Service]
  S --> R[Repository]
  R -->|mongo-driver ctx| M[(MongoDB users)]
  H -.error mapper.-> B
```

## Risks
- Docker, Compose and MongoDB are likely unavailable in the container. The Compose startup and real-Mongo repository tests can't be verified here, and the repository tests skip without `MONGODB_URI`.
- Go 1.27.3 is installed, so a `go` directive of 1.22 to 1.24 resolves fine. The Mongo driver v2 API differs from v1, so use v2 types consistently.
- Dashboard counts must refetch after each mutation. A single stats endpoint avoids drift.
- The 503 mapping must not leak the driver's error text. Log the details server-side only.
- Case-insensitive regex search can't use an index. This is acceptable for an MVP.
- Duplicate-email races are handled by the unique index, not by a pre-check.

## Impact
- Adds new top-level `backend/` and `frontend/` directories, `docker-compose.yml` and `.env.example`, and edits `README.md`.
- No existing code is affected.

## Toolchain
- Go 1.22 or higher (1.27.3 is installed). Already installed.
- Node 22 and npm 10 are installed (no version is pinned in the repo). Already installed.
- Go modules: `go.mongodb.org/mongo-driver/v2`, resolved by `go mod`.
- npm packages: react, react-dom, react-router-dom, vite, typescript, vitest, @​testing-library/react, @​testing-library/user-event, @​testing-library/jest-dom and jsdom.
- Docker and Compose: needed only to run the stack. Not installed and not installable without root, so not run here.
- MongoDB: runs via Compose. Not installed here.

## Test plan
Backend (Go `testing`):
- `service/user_service_test.go` (covers the matching criteria):
  - `TestCreate_Valid`
  - `TestCreate_MissingFields`
  - `TestCreate_InvalidEmail`
  - `TestCreate_DuplicateEmail`
  - `TestGet_MalformedID`
  - `TestGet_NotFound`
  - `TestUpdate_RefreshesUpdatedAt`
  - `TestUpdate_DuplicateEmail`
  - `TestSetStatus_ActiveInactive`
  - `TestSetStatus_Invalid`
  - `TestDelete_NotFound`
  - `TestList_PaginationClamp`
  - `TestStats`
  - `TestContextPropagated`
- `handler/user_handler_test.go` (API integration through the real router, with a fake repository):
  - status codes 201, 200, 400, 404 and 409
  - 503 with a body that has no host or URI
  - an oversized body is rejected
  - CORS allows only the configured origin
  - list search, filter and pagination
  - `/stats` counts
- `repository/filter_test.go`: `TestSearchFilterEscapesRegex` and `TestStatusFilter`.
- `repository/mongo_user_repository_test.go`: CRUD, the unique index, and cancellation. It skips unless `MONGODB_URI` is set.
- `config/config_test.go`: required environment variables, and defaults.

Frontend (Vitest + RTL):
- `UserForm.test.tsx`: shows validation errors and sends no request. Shows an invalid-email error. A 409 shows "A user with this email already exists."
- `UserList.test.tsx`: renders rows. Shows zero data rows plus "No users found." when empty. Search and status filter change the query. The Next page button requests page 2. Delete confirm calls the API. Cancel makes no API call. The activate/deactivate toggle calls the status API.
- `Dashboard.test.tsx`: renders the total, active and inactive counts.
- `api.test.ts`: a network failure or 503 gives "Unable to reach the server. Please try again later."
- `UserDetails.test.tsx`: renders the user's details.

## Commands
```
setup: cd backend && go mod tidy
setup: cd frontend && npm install
build: cd backend && go build ./...
build: cd frontend && npm run build
test: cd backend && go test -v ./...
test: cd frontend && npx vitest run --reporter=verbose
```

## Complexity
L. It is a full-stack greenfield build with three services, about 30 files, and extensive test coverage. Docker and Mongo can't be run here.
