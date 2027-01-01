package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"codeatlas/internal/application"
	"codeatlas/internal/scanner"
	"codeatlas/internal/storage"
)

func TestArchitectureSnapshotAPI(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"a", "b", "a/deep"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for name, src := range map[string]string{"a/a.ts": "import { f } from '../b/b'; f();", "b/b.ts": "export function f() {}", "a/deep/c.ts": "export const c = 1;"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	store, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	snap, err := application.Capture(context.Background(), root, scanner.Options{}, store)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := New(testHost, store)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	base := "/api/v1/snapshots/" + snap.ID + "/architecture"
	call := func(path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://"+testHost+path, nil)
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		return w
	}
	w := call(base)
	if w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body.String())
	}
	var view struct {
		Groups []struct {
			ID string `json:"id"`
		} `json:"groups"`
		Dependencies []json.RawMessage `json:"dependencies"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if len(view.Groups) != 2 || len(view.Dependencies) == 0 {
		t.Fatal(w.Body.String())
	}
	if w = call(base + "?depth=3&levels=2"); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var nested struct {
		Groups []struct {
			Path string `json:"path"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &nested); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, group := range nested.Groups {
		if group.Path == "a/deep" {
			found = true
		}
	}
	if !found {
		t.Fatal("nested group missing", w.Body.String())
	}
	if w = call(base + "?levels=9"); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if w = call(base + "?depth=0"); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if w = call(base + "?group=" + url.QueryEscape("bad")); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w = call(base + "?export=json"); w.Code != 200 {
		t.Fatal(w.Code)
	}
}
