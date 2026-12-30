package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/domains/documents"
	"github.com/leonid6372/docs-service/internal/domains/sessions"
	"github.com/leonid6372/docs-service/internal/domains/users"
	"github.com/leonid6372/docs-service/internal/http/handlers"
	"github.com/leonid6372/docs-service/internal/repositories/postgres"
	"github.com/leonid6372/docs-service/pkg/lrucache"
)

type sessionStore struct {
	user    int
	session *domains.Session
	err     error
}

func (s *sessionStore) CreateSession(_ context.Context, session *domains.Session) error {
	if s.err != nil {
		return s.err
	}
	s.session = session
	return nil
}

func (s *sessionStore) GetSessionByDigest(_ context.Context, digest []byte) (*domains.Session, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.user != 0 {
		return &domains.Session{UserID: s.user, ExpiresAt: time.Now().Add(time.Hour)}, nil
	}
	if s.session == nil || !bytes.Equal(digest, s.session.TokenDigest) {
		return nil, postgres.ErrNotFound
	}
	return s.session, nil
}

func (s *sessionStore) DeleteSessionByDigest(_ context.Context, digest []byte) error {
	if s.err != nil {
		return s.err
	}
	if s.session != nil && bytes.Equal(digest, s.session.TokenDigest) {
		s.session = nil
	}
	return nil
}

type store struct {
	domains.DocumentsRepo
	domains.FilesRepo
	account            *domains.User
	doc                *domains.Document
	downloads, queries int
	viewer, owner      int
}

func (s *store) CreateJSONDocument(_ context.Context, doc *domains.Document) error {
	doc.ID = uuid.New()
	s.doc = doc
	return nil
}

func (s *store) CreateFileDocument(_ context.Context, doc *domains.Document) error {
	s.doc = doc
	return nil
}

func (s *store) UploadFile(context.Context, *domains.Document) (string, error) {
	return "test-etag", nil
}

func (s *store) GetDocumentByID(_ context.Context, id uuid.UUID) (*domains.Document, error) {
	if s.doc == nil || s.doc.ID != id {
		return nil, postgres.ErrNotFound
	}
	return s.doc, nil
}

func (s *store) DownloadFile(context.Context, uuid.UUID) ([]byte, error) {
	s.downloads++
	return []byte("abc"), nil
}

func (s *store) UpdateDocumentEtagAndStatus(context.Context, uuid.UUID, *string, *string) error {
	return nil
}

func (s *store) DeleteDocumentByIDs(context.Context, []uuid.UUID) error {
	s.doc = nil
	return nil
}

func (s *store) CreateUser(_ context.Context, user *domains.User) error {
	if s.account != nil && s.account.Login == user.Login {
		return postgres.ErrLoginDuplicate
	}
	user.ID = 1
	s.account = user
	return nil
}

func (s *store) GetUserByLogin(_ context.Context, login string) (*domains.User, error) {
	if s.account == nil || s.account.Login != login {
		return nil, postgres.ErrNotFound
	}
	return s.account, nil
}

func (s *store) GetDocsList(_ context.Context, viewer, owner, limit int, key, value string, filter bool) ([]domains.Doc, error) {
	s.queries++
	s.viewer, s.owner = viewer, owner
	if filter && key != "name" {
		return nil, postgres.ErrFilterKey
	}
	return []domains.Doc{{Name: value}}, nil
}

func (s *store) SendMessage(string, any) error { return nil }

func testServer(t *testing.T, data *store, auth *sessionStore) http.Handler {
	t.Helper()
	return testServerWithAdmin(t, data, auth, "test-admin-token01")
}

func testServerWithAdmin(t *testing.T, data *store, auth *sessionStore, adminToken string) http.Handler {
	t.Helper()
	docs, _ := lrucache.NewLRUCache[string](3)
	lists, _ := lrucache.NewLRUCache[int](3)
	service := documents.NewService(1, data, data, data, docs, lists, data)
	tokens := sessions.NewService(adminToken, 60, auth)
	return NewServer(t.Context(), "", tokens, handlers.NewHandlers(users.NewService(data), tokens, service)).echo
}

func request(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestSwaggerRedirect(t *testing.T) {
	server := testServer(t, new(store), new(sessionStore))
	rec := request(server, "GET", "/api/swagger", "")
	location := rec.Header().Get("Location")
	if rec.Code != http.StatusFound || location == "" {
		t.Fatalf("expected Swagger redirect, got %d to %q", rec.Code, location)
	}
	if dest := request(server, "GET", location, ""); dest.Code != 200 || !strings.Contains(dest.Body.String(), "SwaggerUIBundle") {
		t.Fatalf("Swagger redirect to %q returned %d, want the Swagger UI", location, dest.Code)
	}
}

func TestSwagger(t *testing.T) {
	server := testServer(t, new(store), new(sessionStore))
	get := func(path string, status int) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != status {
			t.Fatalf("GET %s returned %d, want %d", path, rec.Code, status)
		}
		return rec
	}

	if !strings.Contains(get("/api/swagger/index.html", http.StatusOK).Body.String(), "SwaggerUIBundle") {
		t.Error("missing Swagger UI")
	}
	get("/api/swagger/swagger-ui-bundle.js", http.StatusOK)
	get("/api/swagger/swagger-ui.css", http.StatusOK)

	var spec struct {
		Paths map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(get("/api/swagger/doc.json", http.StatusOK).Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	if _, ok := spec.Paths["/api/auth/{token}"]; !ok {
		t.Error("missing logout endpoint in Swagger specification")
	}
}

func TestDocumentUpload(t *testing.T) {
	const fileMeta = `{"name":"sample","file":true,"mime":"text/plain","token":"test"}`
	const jsonMeta = `{"name":"sample","token":"test","grant":["reader01"]}`
	for _, tc := range []struct {
		name, meta, body, file string
		status                 int
	}{
		{"json", jsonMeta, `{"value":1}`, "", 200},
		{"numeric grant", `{"name":"sample","token":"test","grant":[42]}`, "{}", "", 400},
		{"file", fileMeta, "", "abc", 200},
		{"missing token", `{"name":"sample"}`, "{}", "", 401},
		{"malformed metadata", "{", "{}", "", 400},
		{"invalid mime", `{"name":"sample","token":"test","file":true,"mime":"bad mime"}`, "", "abc", 400},
		{"null metadata", "null", "{}", "", 400},
		{"invalid JSON", jsonMeta, "{", "", 400},
		{"missing file", fileMeta, "", "", 400},
		{"oversize", fileMeta, "", strings.Repeat("x", (1<<20)+1), 400},
		{"request too large", fileMeta, "", strings.Repeat("x", 2<<20), 400},
		{"mixed bodies", fileMeta, "{}", "abc", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := new(store)
			handler := testServer(t, data, &sessionStore{user: 1})
			var buf bytes.Buffer
			w := multipart.NewWriter(&buf)
			if err := w.WriteField("meta", tc.meta); err != nil {
				t.Fatal(err)
			}
			if err := w.WriteField("json", tc.body); err != nil {
				t.Fatal(err)
			}
			if tc.file != "" {
				part, err := w.CreateFormFile("file", "example.txt")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := part.Write([]byte(tc.file)); err != nil {
					t.Fatal(err)
				}
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest("POST", "/api/docs", &buf)
			req.Header.Set("Content-Type", w.FormDataContentType())
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.status || !json.Valid(rec.Body.Bytes()) {
				t.Fatalf("response %d %s", rec.Code, rec.Body)
			}
			if tc.status != 200 {
				if data.doc != nil {
					t.Fatal("invalid upload was persisted")
				}
				return
			}
			doc := data.doc
			if doc == nil || doc.UserID != 1 || doc.Size != int64(len(tc.file)+len(tc.body)) || string(doc.File) != tc.file || string(doc.JSONBody) != tc.body {
				t.Fatalf("document = %+v", doc)
			}
			if doc.IsFile && doc.JSONBody != nil {
				t.Fatal("file must have SQL NULL body")
			}
			if !doc.IsFile && (len(doc.LoginsGrant) != 1 || doc.LoginsGrant[0] != "reader01") {
				t.Fatalf("grant logins = %v", doc.LoginsGrant)
			}
			if doc.IsFile && !strings.Contains(rec.Body.String(), `"file":"sample"`) {
				t.Fatalf("missing uploaded file name in %s", rec.Body)
			}
		})
	}
}

func TestDocumentByIDQueryToken(t *testing.T) {
	path := "/api/docs/" + uuid.NewString()
	handler := testServer(t, new(store), &sessionStore{user: 1})
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		if rec := request(handler, method, path, `{"token":"test"}`); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s with body token returned %d, want 401", method, rec.Code)
		}
		if rec := request(handler, method, path+"?token=test", "{"); rec.Code != http.StatusNotFound {
			t.Errorf("%s with query token and invalid body returned %d, want 404 for missing document", method, rec.Code)
		}
	}
}

func TestFileHeadAndGet(t *testing.T) {
	id := uuid.New()
	path := "/api/docs/" + id.String() + "?token=test"
	data := &store{doc: &domains.Document{ID: id, UserID: 1, IsFile: true, Size: 3, Mime: "text/plain", Etag: "tag", UpdatedAt: time.Unix(0, 0)}}
	auth := &sessionStore{user: 1}
	handler := testServer(t, data, auth)
	head := request(handler, "HEAD", path, "")
	if head.Code != 200 || head.Body.Len() != 0 || data.downloads != 0 || head.Header().Get("Content-Length") != "3" ||
		head.Header().Get("ETag") != `"tag"` || head.Header().Get("Last-Modified") != "Thu, 01 Jan 1970 00:00:00 GMT" {
		t.Fatalf("HEAD = %+v", head)
	}
	for range 2 {
		rec := request(handler, "GET", path, "")
		if rec.Code != 200 || rec.Body.String() != "abc" || data.downloads != 1 || data.doc.File != nil {
			t.Fatalf("GET = %+v, downloads = %d", rec, data.downloads)
		}
	}
	auth.user = 2
	if rec := request(handler, "GET", path, ""); rec.Code != 403 {
		t.Fatalf("private cached GET = %d", rec.Code)
	}
	auth.err = errors.New("session store unavailable")
	if rec := request(handler, "GET", path, ""); rec.Code != 500 || !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("session error response = %d %s", rec.Code, rec.Body)
	}
}

func TestDocumentsListQueryParams(t *testing.T) {
	handler := testServer(t, new(store), &sessionStore{user: 1})
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		for _, tc := range []struct {
			query, body string
			status      int
		}{
			{"token=abc&limit=2", "", http.StatusOK},
			{"token=abc&limit=2", "{", http.StatusOK},
			{"", `{"token":"abc","limit":2}`, http.StatusUnauthorized},
			{"token=abc", `{"limit":2}`, http.StatusBadRequest},
			{"token=abc&limit=invalid", "", http.StatusBadRequest},
			{"token=abc&limit=0", "", http.StatusBadRequest},
			{"token=abc&limit=2&key=name", "", http.StatusBadRequest},
			{"token=abc&limit=2&value=test", "", http.StatusBadRequest},
		} {
			rec := request(handler, method, "/api/docs?"+tc.query, tc.body)
			if rec.Code != tc.status {
				t.Errorf("%s query %q with body %q returned %d, want %d", method, tc.query, tc.body, rec.Code, tc.status)
			}
			if method == http.MethodHead && rec.Body.Len() != 0 {
				t.Errorf("HEAD %q returned a response body", tc.query)
			}
		}
	}
}

func TestListCacheAndDelete(t *testing.T) {
	id := uuid.New()
	path := "/api/docs/" + id.String()
	data := &store{doc: &domains.Document{ID: id, UserID: 1, Grant: []int{2}, JSONBody: []byte("{}"), Mime: "application/json"}}
	data.account = &domains.User{ID: 1, Login: "owner"}
	auth := &sessionStore{user: 1}
	handler := testServer(t, data, auth)
	const listPath = "/api/docs?token=abc&"
	for _, tc := range []struct {
		query           string
		status, queries int
	}{
		{"limit=2", 200, 1},
		{"limit=2", 200, 1},
		{"limit=1", 200, 2},
		{"limit=1&key=name&value=abc", 200, 3},
		{"limit=1&key=bad&value=x", 400, 4},
	} {
		rec := request(handler, "GET", listPath+tc.query, "")
		if rec.Code != tc.status || data.queries != tc.queries {
			t.Fatalf("%s got %d, queries %d", tc.query, rec.Code, data.queries)
		}
	}
	auth.user = 2
	if rec := request(handler, "GET", listPath+"limit=1&login=owner", ""); rec.Code != 200 || data.viewer != 2 || data.owner != 1 {
		t.Fatal("owner and viewer must remain distinct")
	}
	if rec := request(handler, "GET", path+"?token=abc", ""); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	if rec := request(handler, "DELETE", path, `{"token":"abc"}`); rec.Code != 403 {
		t.Fatal("reader deleted document")
	}
	auth.user = 1
	if rec := request(handler, "DELETE", path, `{"token":"abc"}`); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	if rec := request(handler, "GET", path+"?token=abc", ""); rec.Code != 404 {
		t.Fatal("stale cached document")
	}
	if rec := request(handler, "GET", listPath+"limit=1&key=name&value=abc", ""); rec.Code != 200 || data.queries != 6 {
		t.Fatal("stale cached list")
	}
}
