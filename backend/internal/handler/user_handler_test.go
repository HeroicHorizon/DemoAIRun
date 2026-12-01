package handler

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"forgeflow/usermgmt/internal/apperror"
	"forgeflow/usermgmt/internal/model"
	"forgeflow/usermgmt/internal/repository"
	"forgeflow/usermgmt/internal/service"
)

const origin = "http://localhost:3000"

func newServer(repo repository.UserRepository) http.Handler {
	h := NewUserHandler(service.NewUserService(repo, 2), 512)
	return NewRouter(h, origin)
}

func do(t *testing.T, srv http.Handler, method, path, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func userJSON(email string) string {
	return `{"firstName":"John","lastName":"Doe","email":"` + email + `","phone":"+91123","department":"Eng","designation":"SE"}`
}

func create(t *testing.T, srv http.Handler, email string) string {
	rec, out := do(t, srv, "POST", "/api/v1/users", userJSON(email))
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	return out["data"].(map[string]any)["id"].(string)
}

func TestCRUDFlow(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	id := create(t, srv, "a@b.com")

	rec, out := do(t, srv, "GET", "/api/v1/users/"+id, "")
	if rec.Code != 200 || out["data"].(map[string]any)["email"] != "a@b.com" {
		t.Fatalf("get: %d %s", rec.Code, rec.Body)
	}
	rec, out = do(t, srv, "PUT", "/api/v1/users/"+id, strings.Replace(userJSON("a@b.com"), "John", "Jane", 1))
	if rec.Code != 200 || out["data"].(map[string]any)["firstName"] != "Jane" {
		t.Fatalf("put: %d %s", rec.Code, rec.Body)
	}
	rec, out = do(t, srv, "PATCH", "/api/v1/users/"+id+"/status", `{"status":"INACTIVE"}`)
	if rec.Code != 200 || out["data"].(map[string]any)["status"] != "INACTIVE" {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body)
	}
	if rec, _ = do(t, srv, "DELETE", "/api/v1/users/"+id, ""); rec.Code != 200 {
		t.Fatalf("delete: %d", rec.Code)
	}
	if rec, _ = do(t, srv, "GET", "/api/v1/users/"+id, ""); rec.Code != 404 {
		t.Fatalf("get after delete: %d", rec.Code)
	}
}

func TestErrorStatusCodes(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	id := create(t, srv, "a@b.com")
	create(t, srv, "c@d.com")
	missing := "64b7f0c2a1b2c3d4e5f60718"
	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"duplicate create", "POST", "/api/v1/users", userJSON("a@b.com"), 409},
		{"missing fields", "POST", "/api/v1/users", `{}`, 400},
		{"invalid email", "POST", "/api/v1/users", userJSON("bad"), 400},
		{"malformed json", "POST", "/api/v1/users", `{`, 400},
		{"unknown field", "POST", "/api/v1/users", `{"foo":1}`, 400},
		{"malformed id", "GET", "/api/v1/users/xyz", "", 400},
		{"unknown id", "GET", "/api/v1/users/" + missing, "", 404},
		{"update duplicate", "PUT", "/api/v1/users/" + id, userJSON("c@d.com"), 409},
		{"bad status", "PATCH", "/api/v1/users/" + id + "/status", `{"status":"BANNED"}`, 400},
		{"delete unknown", "DELETE", "/api/v1/users/" + missing, "", 404},
		{"oversized body", "POST", "/api/v1/users", `{"firstName":"` + strings.Repeat("a", 1000) + `"}`, 413},
	}
	for _, c := range cases {
		rec, out := do(t, srv, c.method, c.path, c.body)
		if rec.Code != c.want {
			t.Errorf("%s: got %d want %d (%s)", c.name, rec.Code, c.want, rec.Body)
		}
		if out["success"] != false {
			t.Errorf("%s: success should be false", c.name)
		}
	}
}

func TestDuplicateMessage(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	create(t, srv, "a@b.com")
	_, out := do(t, srv, "POST", "/api/v1/users", userJSON("a@b.com"))
	if out["error"].(map[string]any)["message"] != "A user with this email already exists." {
		t.Fatalf("%v", out)
	}
}

type downRepo struct{ *repository.MemoryUserRepository }

func (downRepo) List(context.Context, model.ListQuery) ([]model.User, int64, error) {
	return nil, 0, apperror.ErrUnavailable
}
func (downRepo) Stats(context.Context) (model.Stats, error) { return model.Stats{}, apperror.ErrUnavailable }

func TestUnavailableIs503WithoutLeaks(t *testing.T) {
	srv := newServer(downRepo{repository.NewMemoryUserRepository()})
	for _, p := range []string{"/api/v1/users", "/api/v1/users/stats"} {
		rec, _ := do(t, srv, "GET", p, "")
		body := rec.Body.String()
		if rec.Code != 503 {
			t.Fatalf("%s: %d", p, rec.Code)
		}
		for _, bad := range []string{"mongodb://", "goroutine", ".go:", "localhost", "27017"} {
			if strings.Contains(body, bad) {
				t.Fatalf("leak %q in %s", bad, body)
			}
		}
	}
}

func TestListSearchFilterPagination(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	ids := []string{create(t, srv, "a@x.com"), create(t, srv, "b@x.com"), create(t, srv, "c@x.com")}
	do(t, srv, "PATCH", "/api/v1/users/"+ids[0]+"/status", `{"status":"INACTIVE"}`)

	data := func(path string) map[string]any {
		_, out := do(t, srv, "GET", path, "")
		return out["data"].(map[string]any)
	}
	d := data("/api/v1/users?page=1&pageSize=2")
	if len(d["items"].([]any)) != 2 || d["total"].(float64) != 3 {
		t.Fatalf("page1 %v", d)
	}
	if d = data("/api/v1/users?page=2&pageSize=2"); len(d["items"].([]any)) != 1 {
		t.Fatalf("page2 %v", d)
	}
	if d = data("/api/v1/users?status=INACTIVE"); d["total"].(float64) != 1 {
		t.Fatalf("inactive %v", d)
	}
	if d = data("/api/v1/users?status=ACTIVE"); d["total"].(float64) != 2 {
		t.Fatalf("active %v", d)
	}
	if d = data("/api/v1/users?search=b@x"); d["total"].(float64) != 1 {
		t.Fatalf("search %v", d)
	}
	if d = data("/api/v1/users?search=zzz"); len(d["items"].([]any)) != 0 {
		t.Fatalf("empty %v", d)
	}
	if rec, _ := do(t, srv, "GET", "/api/v1/users?status=BAD", ""); rec.Code != 400 {
		t.Fatalf("bad status filter: %d", rec.Code)
	}
}

func TestStatsEndpoint(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	id := create(t, srv, "a@x.com")
	create(t, srv, "b@x.com")
	do(t, srv, "PATCH", "/api/v1/users/"+id+"/status", `{"status":"INACTIVE"}`)
	_, out := do(t, srv, "GET", "/api/v1/users/stats", "")
	d := out["data"].(map[string]any)
	if d["total"].(float64) != 2 || d["active"].(float64) != 1 || d["inactive"].(float64) != 1 {
		t.Fatalf("%v", d)
	}
}

func TestCORSOnlyConfiguredOrigin(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	for o, want := range map[string]string{origin: origin, "http://evil.com": ""} {
		req := httptest.NewRequest("OPTIONS", "/api/v1/users", nil)
		req.Header.Set("Origin", o)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("origin %s: got %q want %q", o, got, want)
		}
	}
}

func TestCancelledContextPropagates(t *testing.T) {
	repo := repository.NewMemoryUserRepository()
	srv := newServer(repo)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	cancel()
	req := httptest.NewRequest("GET", "/api/v1/users", nil).WithContext(ctx)
	srv.ServeHTTP(httptest.NewRecorder(), req)
	if repo.LastCtx == nil || repo.LastCtx.Err() == nil {
		t.Fatal("repository did not receive the request context")
	}
}

func TestHealthz(t *testing.T) {
	if rec, _ := do(t, newServer(repository.NewMemoryUserRepository()), "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
}

func exportRecords(t *testing.T, srv http.Handler, path string) (*httptest.ResponseRecorder, [][]string) {
	t.Helper()
	rec, _ := do(t, srv, "GET", path, "")
	recs, err := csv.NewReader(strings.NewReader(rec.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v\n%s", err, rec.Body)
	}
	return rec, recs
}

func TestExportCSV_HeaderAndRows(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	for _, e := range []string{"a@b.com", "b@b.com", "c@b.com"} {
		create(t, srv, e)
	}
	rec, recs := exportRecords(t, srv, "/api/v1/users/export")
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), "users.csv") {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	if len(recs) != 4 {
		t.Fatalf("records: %d", len(recs))
	}
	want := "id,firstName,lastName,email,phone,department,designation,status,createdAt,updatedAt"
	if strings.Join(recs[0], ",") != want {
		t.Fatalf("header: %v", recs[0])
	}
}

func TestExportCSV_StatusFilter(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	create(t, srv, "a@b.com")
	create(t, srv, "b@b.com")
	id := create(t, srv, "c@b.com")
	do(t, srv, "PATCH", "/api/v1/users/"+id+"/status", `{"status":"INACTIVE"}`)
	_, recs := exportRecords(t, srv, "/api/v1/users/export?status=ACTIVE")
	if len(recs) != 3 {
		t.Fatalf("records: %d", len(recs))
	}
	for _, r := range recs[1:] {
		if r[7] != "ACTIVE" {
			t.Fatalf("row %v", r)
		}
	}
}

func TestExportCSV_SearchFilter(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	create(t, srv, "alice@b.com")
	create(t, srv, "bob@b.com")
	_, recs := exportRecords(t, srv, "/api/v1/users/export?search=alice")
	if len(recs) != 2 || recs[1][3] != "alice@b.com" {
		t.Fatalf("%v", recs)
	}
}

func TestExportCSV_NoMatchesHeaderOnly(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	rec, recs := exportRecords(t, srv, "/api/v1/users/export")
	if rec.Code != 200 || len(recs) != 1 {
		t.Fatalf("%d %v", rec.Code, recs)
	}
}

func TestExportCSV_CommaInFirstName(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	_, _ = do(t, srv, "POST", "/api/v1/users", strings.Replace(userJSON("a@b.com"), "John", "Doe, John", 1))
	rec, recs := exportRecords(t, srv, "/api/v1/users/export")
	if !strings.Contains(rec.Body.String(), `"Doe, John"`) {
		t.Fatalf("not quoted: %s", rec.Body)
	}
	if len(recs) != 2 || recs[1][1] != "Doe, John" {
		t.Fatalf("%v", recs)
	}
}

func TestExportCSV_InvalidStatus(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	rec, out := do(t, srv, "GET", "/api/v1/users/export?status=BAD", "")
	if rec.Code != 400 || out["success"] != false || strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestExportCSV_IgnoresPagination(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository()) // default page size 2
	for _, e := range []string{"a@b.com", "b@b.com", "c@b.com"} {
		create(t, srv, e)
	}
	_, recs := exportRecords(t, srv, "/api/v1/users/export?page=2&pageSize=1")
	if len(recs) != 4 {
		t.Fatalf("records: %d", len(recs))
	}
}

func TestExportCSV_RouteNotCapturedByID(t *testing.T) {
	srv := newServer(repository.NewMemoryUserRepository())
	rec, _ := do(t, srv, "GET", "/api/v1/users/export", "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "INVALID_ID") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
