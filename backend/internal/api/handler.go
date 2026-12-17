package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"bibliotheque-numerique/internal/store"
)

type Handler struct {
	db  store.Store
	mux *http.ServeMux
}

func New(db store.Store) http.Handler {
	h := &Handler{db: db, mux: http.NewServeMux()}
	h.routes()
	return cors(h.mux)
}
func (h *Handler) routes() {
	h.mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { write(w, 200, map[string]string{"status": "ok"}) })
	h.mux.HandleFunc("GET /api/v1/resources", h.list)
	h.mux.HandleFunc("POST /api/v1/resources", h.create)
	h.mux.HandleFunc("GET /api/v1/resources/{id}", h.get)
	h.mux.HandleFunc("PUT /api/v1/resources/{id}", h.update)
	h.mux.HandleFunc("DELETE /api/v1/resources/{id}", h.delete)
	h.mux.HandleFunc("PUT /api/v1/resources/{id}/favorite", h.favorite)
	h.mux.HandleFunc("GET /api/v1/me/favorites", h.favorites)
	h.mux.HandleFunc("GET /api/v1/me/history", h.history)
	h.mux.HandleFunc("GET /api/v1/teacher/stats", h.stats)
}
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-User-ID, X-User-Role")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	write(w, status, map[string]string{"error": msg})
}
func user(r *http.Request) (int64, bool) {
	n, e := strconv.ParseInt(r.Header.Get("X-User-ID"), 10, 64)
	return n, e == nil && n > 0
}
func id(r *http.Request) (int64, error) { return strconv.ParseInt(r.PathValue("id"), 10, 64) }
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}
	items, total, e := h.db.Search(r.Context(), q.Get("q"), q.Get("type"), q.Get("subject"), q.Get("level"), limit, offset)
	if e != nil {
		fail(w, 500, "internal server error")
		return
	}
	write(w, 200, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset})
}
func decode(r *http.Request) (store.Resource, error) {
	var v store.Resource
	d := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	d.DisallowUnknownFields()
	e := d.Decode(&v)
	if e == nil && (strings.TrimSpace(v.Title) == "" || strings.TrimSpace(v.Type) == "" || strings.TrimSpace(v.FileURL) == "") {
		e = errors.New("title, type and file_url are required")
	}
	return v, e
}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	u, ok := user(r)
	if !ok || r.Header.Get("X-User-Role") != "teacher" {
		fail(w, 403, "teacher access required")
		return
	}
	v, e := decode(r)
	if e != nil {
		fail(w, 400, "invalid resource payload")
		return
	}
	v.UploaderID = u
	v, e = h.db.Create(r.Context(), v)
	if e != nil {
		fail(w, 500, "internal server error")
		return
	}
	write(w, 201, v)
}
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	n, e := id(r)
	if e != nil || n < 1 {
		fail(w, 400, "invalid resource id")
		return
	}
	v, e := h.db.Get(r.Context(), n)
	if errors.Is(e, store.ErrNotFound) {
		fail(w, 404, "resource not found")
		return
	}
	if e != nil {
		fail(w, 500, "internal server error")
		return
	}
	if u, ok := user(r); ok {
		_ = h.db.RecordView(r.Context(), u, n)
	}
	write(w, 200, v)
}
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	u, ok := user(r)
	if !ok || r.Header.Get("X-User-Role") != "teacher" {
		fail(w, 403, "teacher access required")
		return
	}
	n, e := id(r)
	if e != nil || n < 1 {
		fail(w, 400, "invalid resource id")
		return
	}
	existing, e := h.db.Get(r.Context(), n)
	if errors.Is(e, store.ErrNotFound) {
		fail(w, 404, "resource not found")
		return
	}
	if e != nil {
		fail(w, 500, "internal server error")
		return
	}
	if existing.UploaderID != u {
		fail(w, 403, "resource ownership required")
		return
	}
	v, e := decode(r)
	if e != nil {
		fail(w, 400, "invalid resource payload")
		return
	}
	v, e = h.db.Update(r.Context(), n, v)
	if e != nil {
		fail(w, 500, "internal server error")
		return
	}
	write(w, 200, v)
}
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	u, ok := user(r)
	if !ok || r.Header.Get("X-User-Role") != "teacher" {
		fail(w, 403, "teacher access required")
		return
	}
	n, e := id(r)
	if e != nil || n < 1 {
		fail(w, 400, "invalid resource id")
		return
	}
	v, e := h.db.Get(r.Context(), n)
	if errors.Is(e, store.ErrNotFound) {
		fail(w, 404, "resource not found")
		return
	}
	if e != nil {
		fail(w, 500, "internal server error")
		return
	}
	if v.UploaderID != u {
		fail(w, 403, "resource ownership required")
		return
	}
	if e = h.db.Delete(r.Context(), n); e != nil {
		fail(w, 500, "internal server error")
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) favorite(w http.ResponseWriter, r *http.Request) {
	u, ok := user(r)
	if !ok {
		fail(w, 401, "user identity required")
		return
	}
	n, e := id(r)
	if e != nil || n < 1 {
		fail(w, 400, "invalid resource id")
		return
	}
	var body struct {
		Favorite bool `json:"favorite"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		fail(w, 400, "invalid payload")
		return
	}
	if e = h.db.Favorite(r.Context(), u, n, body.Favorite); e != nil {
		fail(w, 500, "internal server error")
		return
	}
	write(w, 200, map[string]bool{"favorite": body.Favorite})
}
func (h *Handler) favorites(w http.ResponseWriter, r *http.Request) {
	u, ok := user(r)
	if !ok {
		fail(w, 401, "user identity required")
		return
	}
	v, e := h.db.Favorites(r.Context(), u)
	if e != nil {
		fail(w, 500, "internal server error")
		return
	}
	write(w, 200, map[string]any{"items": v})
}
func (h *Handler) history(w http.ResponseWriter, r *http.Request) {
	u, ok := user(r)
	if !ok {
		fail(w, 401, "user identity required")
		return
	}
	v, e := h.db.History(r.Context(), u)
	if e != nil {
		fail(w, 500, "internal server error")
		return
	}
	write(w, 200, map[string]any{"items": v})
}
func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	u, ok := user(r)
	if !ok || r.Header.Get("X-User-Role") != "teacher" {
		fail(w, 403, "teacher access required")
		return
	}
	v, e := h.db.Stats(r.Context(), u)
	if e != nil {
		fail(w, 500, "internal server error")
		return
	}
	write(w, 200, v)
}
