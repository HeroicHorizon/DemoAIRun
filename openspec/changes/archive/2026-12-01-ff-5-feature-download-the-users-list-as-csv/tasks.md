# Tasks

## 1. Implementation

- [x] 1.1 backend/internal/repository/user_repository.go: add Export(ctx, q model.ListQuery, fn func(model.User) error) error to the interface. It is a streaming iteration over all matches, with no paging.
- [x] 1.2 backend/internal/repository/mongo_user_repository.go: implement Export. Use buildFilter(q), the same sort as List, and Find with no skip or limit. Iterate with cur.Next/cur.Decode, call fn per user, close the cursor, and map errors with mapErr.
- [x] 1.3 backend/internal/repository/memory_user_repository.go: implement Export. Apply the same status and search filter, sort by email, and call fn per user. Record LastQ and LastCtx.
- [x] 1.4 backend/internal/service/user_service.go: add Export(ctx, q, fn). It reuses the status validation and search trim/cap from List, extracted into a small helper so the logic is not duplicated. It ignores page and pageSize.
- [x] 1.5 backend/internal/handler/user_handler.go: add an Export handler.
- [x] 1.6 backend/internal/handler/middleware.go: add Flush() (or Unwrap()) to statusWriter so that streaming can flush through the logging wrapper.
- [x] 1.7 backend/internal/handler/router.go: register mux.HandleFunc("GET /api/v1/users/export", h.Export).
- [x] 1.8 frontend/src/api/users.ts: add exportUsersCsv(p: {search?, status?}): Promise<Blob>. It uses fetch directly with the base URL, which needs baseUrl exported from client.ts, or a small helper there. On a non-OK response it parses the JSON error and throws ApiError, and on a network failure it throws the unreachable message.
- [x] 1.9 frontend/src/pages/UserList.tsx: add an "Export CSV" button to the filter toolbar. On click it calls exportUsersCsv({search, status}), creates an object URL, clicks an anchor with download="users.csv", revokes the URL, and calls notify('error', …) on failure.
- [x] 1.10 README.md: document the new endpoint, if the README lists the API endpoints.
- [x] 1.11 Write the tests listed in the Test plan.
