package api

import (
	"bibliotheque-numerique/internal/store"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fake struct{ created store.Resource }

func (f *fake) Search(context.Context, string, string, string, string, int, int) ([]store.Resource, int, error) {
	return []store.Resource{}, 0, nil
}
func (f *fake) Get(context.Context, int64) (store.Resource, error) {
	return store.Resource{}, store.ErrNotFound
}
func (f *fake) Create(_ context.Context, r store.Resource) (store.Resource, error) {
	r.ID = 7
	f.created = r
	return r, nil
}
func (f *fake) Update(context.Context, int64, store.Resource) (store.Resource, error) {
	return store.Resource{}, nil
}
func (f *fake) Delete(context.Context, int64) error                        { return nil }
func (f *fake) Favorite(context.Context, int64, int64, bool) error         { return nil }
func (f *fake) Favorites(context.Context, int64) ([]store.Resource, error) { return nil, nil }
func (f *fake) RecordView(context.Context, int64, int64) error             { return nil }
func (f *fake) History(context.Context, int64) ([]store.Resource, error)   { return nil, nil }
func (f *fake) Stats(context.Context, int64) (map[string]int, error)       { return map[string]int{}, nil }
func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	New(&fake{}).ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != 200 {
		t.Fatalf("got %d", w.Code)
	}
}
func TestCreateRequiresTeacher(t *testing.T) {
	w := httptest.NewRecorder()
	New(&fake{}).ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/resources", strings.NewReader(`{"title":"Book","type":"book","file_url":"https://example.org/a.pdf"}`)))
	if w.Code != 403 {
		t.Fatalf("got %d", w.Code)
	}
}
func TestTeacherCanCreateResource(t *testing.T) {
	db := &fake{}
	req := httptest.NewRequest("POST", "/api/v1/resources", strings.NewReader(`{"title":"Book","type":"book","file_url":"https://example.org/a.pdf"}`))
	req.Header.Set("X-User-ID", "12")
	req.Header.Set("X-User-Role", "teacher")
	w := httptest.NewRecorder()
	New(db).ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("got %d: %s", w.Code, w.Body)
	}
	var got store.Resource
	if e := json.Unmarshal(w.Body.Bytes(), &got); e != nil {
		t.Fatal(e)
	}
	if got.ID != 7 || db.created.UploaderID != 12 {
		t.Fatalf("unexpected response or uploader: %+v %+v", got, db.created)
	}
}
func TestInvalidResourcePayload(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/v1/resources", strings.NewReader(`{"title":""}`))
	req.Header.Set("X-User-ID", "12")
	req.Header.Set("X-User-Role", "teacher")
	w := httptest.NewRecorder()
	New(&fake{}).ServeHTTP(w, req)
	if w.Code != 400 {
		t.Fatalf("got %d", w.Code)
	}
}
