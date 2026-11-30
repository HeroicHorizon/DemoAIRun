# Test report

Tested commit `6fc9e1f5011cf5c6a100bd729f592d981019c007` on branch `forgeflow/1-demo`.

Commands from: approved plan v1 (Commands)

30 test cases: 28 passed, 0 failed, 2 skipped.

| Command | Exit | Seconds |
|---|---|---|
| `cd backend && go build ./...` | 0 | 0.3 |
| `cd frontend && npm run build` | 0 | 1.8 |
| `cd backend && go test -v ./...` | 0 | 0.4 |
| `cd frontend && npx vitest run --reporter=verbose` | 0 | 7.3 |
