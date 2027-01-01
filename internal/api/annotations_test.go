package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"codeatlas/internal/annotations"
	"codeatlas/internal/application"
	"codeatlas/internal/scanner"
	"codeatlas/internal/storage"
)

func TestReviewSessionAndEmbeddedFrontend(t *testing.T) {
	root := t.TempDir()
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
	call := func(method, path string, body []byte, authorized bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+testHost+path, bytes.NewReader(body))
		if authorized {
			r.Header.Set("Origin", "http://"+testHost)
			r.Header.Set("X-CodeAtlas-Token", srv.token)
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		return w
	}
	w := call("GET", "/modern/", nil, false)
	if w.Code != 200 || !strings.Contains(w.Body.String(), srv.token) || strings.Contains(w.Body.String(), "__SESSION_TOKEN__") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = call("GET", "/modern/prototype.html", nil, false); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w = call("GET", "/modern/nope", nil, false); w.Code != 404 {
		t.Fatal(w.Code)
	}
	path := "/api/v1/snapshots/" + snap.ID + "/annotations"
	w = call("GET", path, nil, false)
	var review annotations.Sidecar
	if err = json.Unmarshal(w.Body.Bytes(), &review); err != nil {
		t.Fatal(err)
	}
	review.Revision++
	body, _ := json.Marshal(review)
	if w = call("POST", path, body, false); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w = call("POST", path, body, true); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = call("POST", path, body, true); w.Code != 409 {
		t.Fatal(w.Code)
	}
	review.GraphFingerprint = "stale"
	body, _ = json.Marshal(review)
	if w = call("POST", path, body, true); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if w = call("GET", "/api/v1/snapshots/"+snap.ID+"/architecture", nil, false); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = call("POST", path+"/reset", []byte("{}"), true); w.Code != 200 {
		t.Fatal(w.Code)
	}
}
