package handler

import "net/http"

// NewRouter wires routes and middleware.
func NewRouter(h *UserHandler, corsOrigin string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeData(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/v1/users", h.Create)
	mux.HandleFunc("GET /api/v1/users", h.List)
	mux.HandleFunc("GET /api/v1/users/stats", h.Stats)
	mux.HandleFunc("GET /api/v1/users/export", h.Export)
	mux.HandleFunc("GET /api/v1/users/{id}", h.Get)
	mux.HandleFunc("PUT /api/v1/users/{id}", h.Update)
	mux.HandleFunc("PATCH /api/v1/users/{id}/status", h.SetStatus)
	mux.HandleFunc("DELETE /api/v1/users/{id}", h.Delete)
	return Recover(Logging(CORS(corsOrigin, mux)))
}
