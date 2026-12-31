package api

import (
	"encoding/json"
	"strings"
	"testing"

	"codeatlas/internal/application"
	"codeatlas/internal/scanner"
	"context"
)

func TestExchangeEndpoints(t *testing.T) {
	s, root, _ := testServer(t)
	a, err := application.Capture(context.Background(), root, scanner.Options{}, s.store)
	if err != nil {
		t.Fatal(err)
	}
	b, err := application.Capture(context.Background(), root, scanner.Options{}, s.store)
	if err != nil {
		t.Fatal(err)
	}
	query := "/api/v1/diff?before=" + a.ID + "&after=" + b.ID
	w := call(s, "GET", query, "", nil)
	if w.Code != 200 || !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), `"nodeCounts"`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	for _, path := range []string{query + "&limit=501", query + "&offset=-1", query + "&allowDifferentRoots=bad"} {
		if w := call(s, "GET", path, "", nil); w.Code != 400 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
	for _, format := range []string{"json", "graphml", "dot", "mermaid"} {
		w := call(s, "GET", "/api/v1/snapshots/"+a.ID+"/export?format="+format, "", nil)
		if w.Code != 200 || w.Body.Len() == 0 || !strings.Contains(w.Header().Get("Content-Disposition"), "attachment") {
			t.Fatalf("%s: %d", format, w.Code)
		}
	}
	if w := call(s, "GET", "/api/v1/snapshots/"+a.ID+"/export?format=bad", "", nil); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if w := call(s, "GET", "/api/v1/snapshots/invalid/export?format=json", "", nil); w.Code != 404 {
		t.Fatal(w.Code)
	}
}
