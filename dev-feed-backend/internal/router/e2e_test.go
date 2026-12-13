package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/william-franco/dev-feed-backend/internal/auth"
	"github.com/william-franco/dev-feed-backend/internal/config"
	"github.com/william-franco/dev-feed-backend/internal/database"
	"github.com/william-franco/dev-feed-backend/internal/handler"
	"github.com/william-franco/dev-feed-backend/internal/router"
	"github.com/william-franco/dev-feed-backend/internal/store"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("abrir banco: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrar: %v", err)
	}
	cfg := config.Config{AppEnv: "development", JWTIssuer: "dev-feed", JWTAudience: "dev-feed"}
	tokens := auth.NewTokens("test-secret", cfg.JWTIssuer, cfg.JWTAudience, 60, 7)
	h := router.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), handler.New(store.New(db), tokens), tokens)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, srv *httptest.Server, method, path, token string, body any) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, srv.URL+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}

func register(t *testing.T, srv *httptest.Server, name, email string) string {
	t.Helper()
	resp, body := do(t, srv, http.MethodPost, "/api/v1/auth/register", "",
		map[string]string{"name": name, "email": email, "password": "Pass123!"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("register %s: %d %s", email, resp.StatusCode, body)
	}
	var reg struct {
		AccessToken string `json:"accessToken"`
	}
	_ = json.Unmarshal(body, &reg)
	return reg.AccessToken
}

func TestFluxoCompletoDevFeed(t *testing.T) {
	srv := newServer(t)
	anaToken := register(t, srv, "Ana", "ana@test.local")
	bobToken := register(t, srv, "Bob", "bob@test.local")

	if resp, _ := do(t, srv, http.MethodGet, "/api/v1/posts", "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("feed deveria ser público: %d", resp.StatusCode)
	}
	if resp, _ := do(t, srv, http.MethodPost, "/api/v1/posts", "",
		map[string]any{"title": "X"}); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("criar post sem token deveria ser 401, veio %d", resp.StatusCode)
	}

	resp, body := do(t, srv, http.MethodPost, "/api/v1/posts", anaToken,
		map[string]any{"title": "Dica Go", "content": "Use chi", "latitude": -23.5, "longitude": -46.6})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("criar post: %d %s", resp.StatusCode, body)
	}
	var post struct {
		ID     int64 `json:"id"`
		Author struct {
			AuthorID int64  `json:"authorId"`
			Name     string `json:"name"`
		} `json:"author"`
	}
	_ = json.Unmarshal(body, &post)
	if post.Author.Name != "Ana" || post.Author.AuthorID == 0 {
		t.Fatalf("autor do post incorreto: %s", body)
	}
	postPath := "/api/v1/posts/" + itoa(post.ID)

	if resp, _ := do(t, srv, http.MethodPut, postPath, bobToken, map[string]any{"title": "Hack"}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("outro usuário editar deveria ser 403, veio %d", resp.StatusCode)
	}
	if resp, _ := do(t, srv, http.MethodDelete, postPath, bobToken, nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("outro usuário remover deveria ser 403, veio %d", resp.StatusCode)
	}

	resp, body = do(t, srv, http.MethodPut, postPath, anaToken, map[string]any{"title": "Dica Go v2"})
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("Dica Go v2")) {
		t.Fatalf("autor editar: %d %s", resp.StatusCode, body)
	}

	resp, body = do(t, srv, http.MethodGet, "/api/v1/posts", "", nil)
	var list []map[string]any
	_ = json.Unmarshal(body, &list)
	if resp.StatusCode != http.StatusOK || len(list) != 1 {
		t.Fatalf("lista pública: %d %s", resp.StatusCode, body)
	}

	resp, body = do(t, srv, http.MethodDelete, postPath, anaToken, nil)
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("foi removido permanentemente")) {
		t.Fatalf("autor remover: %d %s", resp.StatusCode, body)
	}
	if resp, _ := do(t, srv, http.MethodGet, postPath, "", nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("post removido deveria ser 404")
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
