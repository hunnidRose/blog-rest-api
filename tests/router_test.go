package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"blog-rest-api/internal/handler"
	"blog-rest-api/internal/logger"
	"blog-rest-api/internal/model"
	"blog-rest-api/internal/storage"
	"blog-rest-api/pkg/auth"

	"golang.org/x/crypto/bcrypt"
)

type testAPI struct {
	router http.Handler
	dir    string
	events *logger.EventLogger
}

func setup(t *testing.T, dir string) testAPI {
	t.Helper()
	store, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	events, err := logger.NewEventLogger(filepath.Join(dir, "logs.txt"))
	if err != nil {
		t.Fatal(err)
	}
	events.Start()
	t.Cleanup(events.Stop)
	tokens := auth.NewJWTManager("test-secret", 1)
	return testAPI{handler.NewRouter(store, tokens, events), dir, events}
}

func (api testAPI) request(t *testing.T, method, path, body, token string, status int) string {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	api.router.ServeHTTP(rec, req)
	if rec.Code != status || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") || !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("%s %s: got %d %q, want %d with JSON", method, path, rec.Code, rec.Body.String(), status)
	}
	if status >= 400 {
		var failure struct{ Error, Message string }
		if err := json.Unmarshal(rec.Body.Bytes(), &failure); err != nil || failure.Error != http.StatusText(status) || failure.Message == "" {
			t.Fatalf("invalid error response: %s", rec.Body.String())
		}
	}
	return rec.Body.String()
}

const (
	registration = `{"username":"Alice","email":"ALICE@example.org","password":"password123"}`
	login        = `{"email":"alice@example.org","password":"password123"}`
	post         = `{"title":"  Go  ","content":"Первая запись"}`
)

func tokenFrom(t *testing.T, body string) string {
	t.Helper()
	var response struct {
		Token string
		User  model.User
	}
	if err := json.Unmarshal([]byte(body), &response); err != nil || response.Token == "" || response.User.ID == 0 || strings.Contains(body, "password") {
		t.Fatal("expected token and public user data")
	}
	return response.Token
}

func TestBlogLifecycle(t *testing.T) {
	t.Parallel()
	api := setup(t, t.TempDir())
	if body := api.request(t, "GET", "/health", "", "", 200); strings.TrimSpace(body) != `{"status":"ok"}` {
		t.Fatal(body)
	}
	if body := api.request(t, "GET", "/posts", "", "", 200); strings.TrimSpace(body) != "[]" {
		t.Fatal(body)
	}
	author := tokenFrom(t, api.request(t, "POST", "/register", registration, "", 201))
	created := api.request(t, "POST", "/posts", post, author, 201)
	var p model.Post
	if err := json.Unmarshal([]byte(created), &p); err != nil || p.Title != "Go" || p.ID != 1 || p.AuthorID != 1 || p.CreatedAt.IsZero() {
		t.Fatal(created)
	}
	if body := api.request(t, "GET", "/posts/1/comments", "", "", 200); strings.TrimSpace(body) != "[]" {
		t.Fatal(body)
	}
	second := `{"username":"Bob","email":"bob@example.org","password":"password456"}`
	reader := tokenFrom(t, api.request(t, "POST", "/api/register", second, "", 201))
	comment := api.request(t, "POST", "/posts/1/comments", `{"text":"Привет"}`, reader, 201)
	var c model.Comment
	if err := json.Unmarshal([]byte(comment), &c); err != nil || c.PostID != 1 || c.AuthorID != 2 || c.ID != 1 || c.Text != "Привет" || c.CreatedAt.IsZero() {
		t.Fatal(comment)
	}
	api.events.Stop()

	data, err := os.ReadFile(filepath.Join(api.dir, "logs.txt"))
	if err != nil || !strings.Contains(string(data), "user 1 created post 1") || !strings.Contains(string(data), "user 2 created comment 1") {
		t.Fatalf("events: %s, error: %v", data, err)
	}
	users, err := os.ReadFile(filepath.Join(api.dir, "users.json"))
	if err != nil || strings.Contains(string(users), "password123") {
		t.Fatal("expected users.json without plaintext passwords")
	}
	var records []struct {
		Hash string `json:"password_hash"`
	}
	if err := json.Unmarshal(users, &records); err != nil || len(records) != 2 || bcrypt.CompareHashAndPassword([]byte(records[0].Hash), []byte("password123")) != nil {
		t.Fatal("expected bcrypt hash")
	}

	restarted := setup(t, api.dir)
	tokenFrom(t, restarted.request(t, "POST", "/api/login", login, "", 200))
	if body := restarted.request(t, "GET", "/api/posts/1", "", "", 200); body != created {
		t.Fatal(body)
	}
	if body := restarted.request(t, "GET", "/posts", "", "", 200); body != "["+strings.TrimSpace(created)+"]\n" {
		t.Fatal(body)
	}
	if body := restarted.request(t, "GET", "/posts/1/comments", "", "", 200); body != "["+strings.TrimSpace(comment)+"]\n" {
		t.Fatal(body)
	}
	if body := restarted.request(t, "GET", "/api/posts/1/comments", "", "", 200); !strings.Contains(body, `"content":"Привет"`) {
		t.Fatal(body)
	}
}

func TestRequestErrors(t *testing.T) {
	t.Parallel()
	api := setup(t, t.TempDir())
	token := tokenFrom(t, api.request(t, "POST", "/register", registration, "", 201))
	cases := []struct {
		method, path, body, token string
		status                    int
	}{
		{"GET", "/unknown", "", "", 404},
		{"GET", "/posts//1", "", "", 404},
		{"OPTIONS", "/posts", "", "", 200},
		{"GET", "/login", "", "", 405},
		{"DELETE", "/posts/1", "", "", 405},
		{"POST", "/register", `{"username":"ALICE","email":"other@example.org","password":"abcdef"}`, "", 409},
		{"POST", "/register", `{"username":"other","email":"alice@example.org","password":"abcdef"}`, "", 409},
		{"POST", "/register", `{"username":"new","email":"a@b.org","password":"123"}`, "", 400},
		{"POST", "/register", `{"username":"new","email":"a@b.org","password":"` + strings.Repeat("я", 37) + `"}`, "", 400},
		{"POST", "/register", `{"username":"   ","email":"a@b.org","password":"123456"}`, "", 400},
		{"POST", "/register", `{"username":"new","email":"invalid","password":"abcdef"}`, "", 400},
		{"POST", "/login", `{"email":"alice@example.org","password":"wrong"}`, "", 401},
		{"POST", "/login", `{"email":"other@example.org","password":"abcdef"}`, "", 401},
		{"POST", "/posts", post, "", 401},
		{"POST", "/posts", post, "invalid", 401},
		{"POST", "/posts", post + "{}", token, 400},
		{"POST", "/posts", "{", token, 400},
		{"POST", "/posts", `{"title":"  ","content":"body"}`, token, 400},
		{"POST", "/posts", `{"title":"` + strings.Repeat("я", 201) + `","content":"body"}`, token, 400},
		{"POST", "/posts", `{"title":"Go","content":" "}`, token, 400},
		{"POST", "/posts", `{"title":"Go","content":"ok","author_id":5}`, token, 400},
		{"POST", "/posts", `{"title":"Go","content":"` + strings.Repeat("x", 1<<20) + `"}`, token, 413},
		{"GET", "/posts/-1", "", "", 400},
		{"GET", "/posts/abc", "", "", 400},
		{"GET", "/posts/9", "", "", 404},
		{"GET", "/posts/9/comments", "", "", 404},
		{"POST", "/posts/9/comments", `{"text":"hello"}`, "", 401},
		{"POST", "/posts/9/comments", `{"text":"hello"}`, token, 404},
		{"POST", "/posts/9/comments", `{"text":" "}`, token, 400},
		{"POST", "/posts/9/comments", `{"text":"` + strings.Repeat("я", 1001) + `"}`, token, 400},
		{"POST", "/posts/9/comments", `{"text":"1","content":"2"}`, token, 400},
	}
	for _, tc := range cases {
		api.request(t, tc.method, tc.path, tc.body, tc.token, tc.status)
	}
}

func TestFailedWrite(t *testing.T) {
	api := setup(t, t.TempDir())
	token := tokenFrom(t, api.request(t, "POST", "/register", registration, "", 201))
	// Имитируем ошибку переименования файла
	path := filepath.Join(api.dir, "posts.json")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	api.request(t, "POST", "/posts", post, token, 500)
	if body := api.request(t, "GET", "/posts", "", "", 200); strings.TrimSpace(body) != "[]" {
		t.Fatal(body)
	}
}
