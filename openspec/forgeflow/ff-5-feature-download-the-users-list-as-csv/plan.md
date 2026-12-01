# Approved plan (version 2)

- Repository: `local:/Users/balajivdongare/go/src/github.com/DemoAIRun`, base branch `main` at `0f88a9803a6fa4d7ff71216107079b146b13bfa0`
- Plan SHA-256: `c63a66b39f4afdd74c866c2b83e09c5797bb9b6824c9edfab8df6b630ed3cdf9` (of the plan as approved; @​-mentions below are neutralised)
- Approval record: https://github.com/HeroicHorizon/DemoAIRun/issues/5#issuecomment-7320648430

---

## Summary
Add `GET /api/v1/users/export`. It streams all users that match the list's `search` and `status` filters as `users.csv`, with no paging. It uses `encoding/csv` and the repository. Add an **Export CSV** button to the users page that downloads the file for the current filters. The change uses the standard library only and adds no dependencies.

## Acceptance criteria
- Given 3 users, pressing Export CSV gives `users.csv` with 1 header row and 3 data rows.
- Given the status filter is ACTIVE, only ACTIVE users are in the file.
- Given a user whose first name contains a comma, that field is quoted correctly, so the CSV parses back to the original value.
- The columns are, in order: id, firstName, lastName, email, phone, department, designation, status, createdAt, updatedAt.

## Facts and assumptions
- [fact] `backend/internal/repository/user_repository.go`: the `UserRepository` interface has only a paged `List(ctx, ListQuery) ([]User, int64, error)`. There is no streaming or iterate method.
- [fact] `backend/internal/repository/mongo_user_repository.go`: `buildFilter(q)` builds the search and status filter. `List` sorts by `createdAt` desc, then `_id` desc, and uses `cur.All`. `mapErr` maps driver errors.
- [fact] `backend/internal/repository/memory_user_repository.go`: the in-memory repo is used by handler and service tests. It sorts by email and has no export method. It records `LastQ`.
- [fact] `backend/internal/service/user_service.go`: `List` validates status (`ACTIVE` or `INACTIVE`), trims search and caps it at 100 runes, and caps the page size at 100.
- [fact] `backend/internal/handler/router.go`: uses Go 1.22+ `ServeMux` patterns. `GET /api/v1/users/{id}` is registered, so `/users/export` must be registered explicitly. A literal path takes precedence over a wildcard, as `/users/stats` already does.
- [fact] `backend/internal/handler/response.go` and `middleware.go`: errors are written as a JSON envelope via `writeError`. The `statusWriter` wrapper embeds `http.ResponseWriter` and does not forward `Flush`.
- [fact] `backend/go.mod`: module `forgeflow/usermgmt`, `go 1.25.0`. The container has go 1.27.3.
- [fact] `frontend/src/api/client.ts`: `request<T>` always parses JSON and reads `body.success`. It cannot be used for a CSV response.
- [fact] `frontend/src/pages/UserList.tsx` holds `search` and `status` state and has a toolbar. `frontend/src/__tests__/UserList.test.tsx` uses `vi.mock('../api/users')` with Vitest and Testing Library.
- [fact] `frontend/package.json`: `npm test` runs `vitest run`. The build is `tsc --noEmit && vite build`.
- [assumption] The export is ordered like the list (`createdAt` desc, `_id` desc).
- [assumption] Mongo `Find` with no skip or limit and `cur.Next` iteration is the "existing repository" streaming approach. Adding a `Stream`/`Export` method to the repository interface is acceptable.
- [assumption] The frontend downloads through `fetch` and a Blob plus a temporary `<a download="users.csv">`, so errors can be shown with `notify`.
- [assumption] The CSV leads with a UTF-8 BOM, or not. The default is no BOM, to keep the "1 header row" assertion simple.
- [assumption] CSV/formula injection (cells starting with `=`, `+`, `-`, `@​`) is not mitigated, since the requirement is only correct quoting. This is listed under Risks.

## Open questions
None.

## Tasks
1. `backend/internal/repository/user_repository.go`: add `Export(ctx, q model.ListQuery, fn func(model.User) error) error` to the interface. It is a streaming iteration over all matches, with no paging.
2. `backend/internal/repository/mongo_user_repository.go`: implement `Export`. Use `buildFilter(q)`, the same sort as `List`, and `Find` with no skip or limit. Iterate with `cur.Next`/`cur.Decode`, call `fn` per user, close the cursor, and map errors with `mapErr`.
3. `backend/internal/repository/memory_user_repository.go`: implement `Export`. Apply the same status and search filter, sort by email, and call `fn` per user. Record `LastQ` and `LastCtx`.
4. `backend/internal/service/user_service.go`: add `Export(ctx, q, fn)`. It reuses the status validation and search trim/cap from `List`, extracted into a small helper so the logic is not duplicated. It ignores page and pageSize.
5. `backend/internal/handler/user_handler.go`: add an `Export` handler.
   - Read `search` and `status` from the query string.
   - Validate before writing any headers, so a bad status still returns the JSON 400 error.
   - Set `Content-Type: text/csv; charset=utf-8` and `Content-Disposition: attachment; filename="users.csv"`.
   - Use `csv.NewWriter`, write the header row, then write one row per user from the service callback.
   - Format `createdAt` and `updatedAt` as RFC3339.
   - Flush at the end and check `cw.Error()`.
   - If an error happens mid-stream, log it with `slog` and stop.
6. `backend/internal/handler/middleware.go`: add `Flush()` (or `Unwrap()`) to `statusWriter` so that streaming can flush through the logging wrapper.
7. `backend/internal/handler/router.go`: register `mux.HandleFunc("GET /api/v1/users/export", h.Export)`.
8. `frontend/src/api/users.ts`: add `exportUsersCsv(p: {search?, status?}): Promise<Blob>`. It uses `fetch` directly with the base URL, which needs `baseUrl` exported from `client.ts`, or a small helper there. On a non-OK response it parses the JSON error and throws `ApiError`, and on a network failure it throws the unreachable message.
9. `frontend/src/pages/UserList.tsx`: add an "Export CSV" button to the filter toolbar. On click it calls `exportUsersCsv({search, status})`, creates an object URL, clicks an anchor with `download="users.csv"`, revokes the URL, and calls `notify('error', …)` on failure.
10. `README.md`: document the new endpoint, if the README lists the API endpoints.
11. Write the tests listed in the Test plan.

## Diagram
```mermaid
sequenceDiagram
    participant U as UserList page
    participant A as api/users.ts
    participant H as Handler.Export
    participant S as UserService.Export
    participant R as Repository.Export
    U->>A: exportUsersCsv(search, status)
    A->>H: GET /api/v1/users/export?search&status
    H->>S: Export(query, fn)
    S->>R: Export(validated query, fn)
    loop each matching user
        R-->>H: fn(user)
        H-->>A: csv row (streamed)
    end
    A-->>U: Blob
    U->>U: download users.csv
```

## Risks
- Route clash: `/users/export` must be registered as a literal path so it is not captured by `/users/{id}`. A test covers this.
- Mid-stream errors: once the headers are sent, the status cannot change. The file may be truncated, and the error is only logged. Validation runs before the first write to reduce this.
- Large exports: Mongo cursor streaming keeps memory flat. There is no row cap, because the request asks for all users.
- CSV formula injection: a cell starting with `=`, `+`, `-` or `@​` can run as a formula when opened in a spreadsheet. This is not addressed, because the request only asks for correct quoting. A follow-up could prefix such cells with `'`.
- The Mongo implementation cannot be tested here without a MongoDB instance. Only the memory repo is covered by automated tests. `mongo_user_repository_test.go` and `filter_test.go` currently test only the pure filter, so `Export` there is unverified.
- Browser download behaviour (the actual file save) is not verifiable in jsdom. Only the API call and the anchor click are tested.

## Impact
- Backend: `repository` (interface plus both implementations), `service`, `handler` (handler, router, middleware).
- Frontend: `api/users.ts`, `api/client.ts` (a small export), `pages/UserList.tsx`.
- Any other implementer of `UserRepository` needs the new method. Only the Mongo and memory repos exist in this repository.
- No new dependencies, no data model change, no config change.

## Toolchain
- Go 1.25.0 minimum per `backend/go.mod`: go 1.27.3 is already installed.
- Node 22.23.5 and npm 10.9.9: already installed. They are used for Vite 5, Vitest 2 and TypeScript 5.9 (from `frontend/package.json`).
- No other tools needed.

## Test plan
Backend (Go `testing`, in `backend/internal/handler/user_handler_test.go`, using the memory repo and `httptest`):
- `TestExportCSV_HeaderAndRows` (criterion 1): create 3 users, `GET /api/v1/users/export`, and expect 200, `Content-Type` starting with `text/csv`, and a `Content-Disposition` containing `users.csv`. Parse with `csv.NewReader` and expect 4 records. The header equals the 10 columns in order.
- `TestExportCSV_StatusFilter` (criterion 2): create 3 users and set one to INACTIVE. `?status=ACTIVE` returns only ACTIVE rows, 3 records in this case (header plus 2).
- `TestExportCSV_SearchFilter` (the same filters as the list): `?search=` returns only matching users.
- `TestExportCSV_CommaInFirstName` (criterion 3): the first name is `Doe, John`. The raw body contains `"Doe, John"`, and parsing returns the original value.
- `TestExportCSV_InvalidStatus`: `?status=BAD` returns 400 with the JSON error envelope and no CSV.
- `TestExportCSV_IgnoresPagination`: with a service default page size of 2 (as in `newServer`) and 3 users, all 3 data rows are returned.
- `TestExportCSV_RouteNotCapturedByID`: `/api/v1/users/export` is not handled as `{id}`, so it does not return an invalid ID error.

Backend (`backend/internal/service/user_service_test.go`):
- `TestExportValidatesStatusAndTrimsSearch`: the repo's `LastQ` shows the trimmed search, and an invalid status returns a validation error.

Frontend (Vitest, `frontend/src/__tests__/UserList.test.tsx` and `api.test.ts`):
- `UserList: Export CSV button calls exportUsersCsv with current filters` (criteria 1 and 2): mock `exportUsersCsv`, select ACTIVE and type a search, click Export CSV, and expect a call with `{search, status: 'ACTIVE'}`.
- `UserList: shows an error notification when export fails`.
- `api: exportUsersCsv requests /api/v1/users/export with search and status query` (mock `fetch`; asserts the URL and the returned Blob).
- `api: exportUsersCsv throws ApiError on non-OK JSON error`.

## Commands
```
setup: cd frontend && npm ci
build: cd backend && go build ./...
build: cd frontend && npm run build
test: cd backend && go test -v ./...
test: cd frontend && npx vitest run --reporter=verbose
```

## Complexity
M: it touches 3 backend layers plus the frontend, but each change is small and follows existing patterns. The main care points are route precedence and streaming through the logging wrapper.
