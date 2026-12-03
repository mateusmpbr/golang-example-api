package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mateusmpbr/golang-example-api/internal/task"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(New(task.NewStore(), logger))
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, method, url, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func decode[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return v
}

func TestTaskCRUD(t *testing.T) {
	srv := newTestServer(t)

	// Criar
	resp := do(t, http.MethodPost, srv.URL+"/tasks", `{"title":"Estudar Go"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: status %d", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/tasks/1" {
		t.Errorf("Location = %q", loc)
	}
	created := decode[task.Task](t, resp)
	if created.ID != 1 || created.Title != "Estudar Go" || created.Done {
		t.Fatalf("create: corpo inesperado %+v", created)
	}

	// Buscar
	resp = do(t, http.MethodGet, srv.URL+"/tasks/1", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get: status %d", resp.StatusCode)
	}

	// Atualizar
	resp = do(t, http.MethodPatch, srv.URL+"/tasks/1", `{"done":true}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update: status %d", resp.StatusCode)
	}
	updated := decode[task.Task](t, resp)
	if !updated.Done || updated.Title != "Estudar Go" {
		t.Fatalf("update: corpo inesperado %+v", updated)
	}

	// Listar
	resp = do(t, http.MethodGet, srv.URL+"/tasks", "")
	list := decode[[]task.Task](t, resp)
	if len(list) != 1 {
		t.Fatalf("list: esperado 1 item, veio %d", len(list))
	}

	// Remover
	resp = do(t, http.MethodDelete, srv.URL+"/tasks/1", "")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: status %d", resp.StatusCode)
	}
	resp = do(t, http.MethodGet, srv.URL+"/tasks/1", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get após delete: status %d", resp.StatusCode)
	}
}

func TestErrors(t *testing.T) {
	srv := newTestServer(t)

	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"título vazio", http.MethodPost, "/tasks", `{"title":"  "}`, http.StatusUnprocessableEntity},
		{"JSON inválido", http.MethodPost, "/tasks", `{`, http.StatusBadRequest},
		{"campo desconhecido", http.MethodPost, "/tasks", `{"foo":1}`, http.StatusBadRequest},
		{"id inválido", http.MethodGet, "/tasks/abc", "", http.StatusBadRequest},
		{"inexistente", http.MethodGet, "/tasks/99", "", http.StatusNotFound},
		{"método não permitido", http.MethodPut, "/tasks/1", `{}`, http.StatusMethodNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp := do(t, tc.method, srv.URL+tc.path, tc.body)
			if resp.StatusCode != tc.want {
				t.Errorf("status = %d, esperado %d", resp.StatusCode, tc.want)
			}
		})
	}
}
