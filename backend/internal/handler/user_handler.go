package handler

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"forgeflow/usermgmt/internal/apperror"
	"forgeflow/usermgmt/internal/model"
	"forgeflow/usermgmt/internal/service"
)

// UserHandler serves the /api/v1/users endpoints.
type UserHandler struct {
	svc          *service.UserService
	maxBodyBytes int64
}

func NewUserHandler(svc *service.UserService, maxBodyBytes int64) *UserHandler {
	return &UserHandler{svc: svc, maxBodyBytes: maxBodyBytes}
}

func (h *UserHandler) decode(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, h.maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return err
		}
		msg := "Malformed JSON body."
		if errors.Is(err, io.EOF) {
			msg = "Request body is required."
		}
		return &apperror.ValidationError{Fields: map[string]string{"body": msg}}
	}
	return nil
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in model.UserInput
	if err := h.decode(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	u, err := h.svc.Create(r.Context(), in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeData(w, http.StatusCreated, u)
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	page, _ := strconv.Atoi(qs.Get("page"))
	size, _ := strconv.Atoi(qs.Get("pageSize"))
	res, err := h.svc.List(r.Context(), model.ListQuery{Search: qs.Get("search"), Status: qs.Get("status"), Page: page, PageSize: size})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, res)
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	u, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, u)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	var in model.UserInput
	if err := h.decode(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	u, err := h.svc.Update(r.Context(), r.PathValue("id"), in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, u)
}

func (h *UserHandler) SetStatus(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Status string `json:"status"`
	}
	if err := h.decode(w, r, &body); err != nil {
		writeError(w, r, err)
		return
	}
	u, err := h.svc.SetStatus(r.Context(), r.PathValue("id"), body.Status)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, u)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), r.PathValue("id")); err != nil {
		writeError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (h *UserHandler) Stats(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.Stats(r.Context())
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, s)
}

var exportHeader = []string{"id", "firstName", "lastName", "email", "phone", "department", "designation", "status", "createdAt", "updatedAt"}

// Export streams the users matching search and status as users.csv.
func (h *UserHandler) Export(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	q := model.ListQuery{Search: qs.Get("search"), Status: qs.Get("status")}
	var cw *csv.Writer
	start := func() error {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="users.csv"`)
		cw = csv.NewWriter(w)
		return cw.Write(exportHeader)
	}
	err := h.svc.Export(r.Context(), q, func(u model.User) error {
		if cw == nil {
			if err := start(); err != nil {
				return err
			}
		}
		return cw.Write([]string{
			u.ID.Hex(), u.FirstName, u.LastName, u.Email, u.Phone, u.Department, u.Designation, u.Status,
			u.CreatedAt.Format(time.RFC3339), u.UpdatedAt.Format(time.RFC3339),
		})
	})
	if cw == nil {
		// nothing written yet: report errors as JSON, otherwise send a header-only file
		if err != nil {
			writeError(w, r, err)
			return
		}
		_ = start()
	} else if err != nil {
		slog.Error("export failed mid-stream", "error", err)
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		slog.Error("export write failed", "error", err)
	}
}
