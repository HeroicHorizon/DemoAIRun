# Test report

Tested commit `e5a93dbf1d59e3158ec162a212b187a249b4c988` on branch `forgeflow/5-feature-download-the-users-list-as-csv`.

Commands from: approved plan v2 (Commands)

39 test cases: 37 passed, 0 failed, 2 skipped.

| Command | Exit | Seconds |
|---|---|---|
| `cd backend && go build ./...` | 0 | 0.3 |
| `cd frontend && npm run build` | 0 | 1.6 |
| `cd backend && go test -v ./...` | 0 | 0.5 |
| `cd frontend && npx vitest run --reporter=verbose` | 0 | 6.1 |
