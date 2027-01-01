package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"codeatlas/internal/storage"
)

const testHost = "127.0.0.1:12345"

func testServer(t *testing.T) (*Server, string, string) {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "project")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"a.ts": "import { b } from './b'; export function a() { return b(); }",
		"b.ts": "import { a } from './a'; export function b() { return a(); }",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	store, err := storage.Open(filepath.Join(base, "store"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(testHost, store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s, root, base
}

func call(s *Server, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://"+testHost+path, strings.NewReader(body))
	for k, v := range headers {
		if k == "Host" {
			r.Host = v
		} else {
			r.Header.Set(k, v)
		}
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func auth(s *Server) map[string]string {
	return map[string]string{"Origin": "http://" + testHost, "X-CodeAtlas-Token": s.token, "Content-Type": "application/json"}
}

func TestSecurityBoundary(t *testing.T) {
	s, root, _ := testServer(t)
	body, _ := json.Marshal(map[string]string{"root": root})
	tests := []struct {
		method, path string
		headers      map[string]string
		status       int
	}{
		{"GET", "/", map[string]string{"Host": "evil.example:12345"}, 403},
		{"GET", "/", map[string]string{"Origin": "https://evil.example"}, 403},
		{"GET", "/api/v1/snapshots", map[string]string{"Sec-Fetch-Site": "cross-site"}, 403},
		{"POST", "/api/v1/scans", nil, 403},
		{"POST", "/api/v1/scans", map[string]string{"Origin": "http://" + testHost}, 403},
		{"POST", "/api/v1/scans", map[string]string{"Origin": "http://evil.example", "X-CodeAtlas-Token": s.token}, 403},
		{"POST", "/api/v1/scans", map[string]string{"X-CodeAtlas-Token": s.token}, 403},
		{"GET", "/files/anything", nil, 404},
	}
	for _, tc := range tests {
		w := call(s, tc.method, tc.path, string(body), tc.headers)
		if w.Code != tc.status {
			t.Errorf("%s %s %v: %d %s", tc.method, tc.path, tc.headers, w.Code, w.Body.String())
		}
	}
	w := call(s, "GET", "/", "", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), s.token) || strings.Contains(w.Body.String(), "__SESSION_TOKEN__") {
		t.Fatal("missing session token")
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") || w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unsafe headers")
	}
	for _, path := range []string{"/app.js", "/diagram.js", "/style.css"} {
		if w := call(s, "GET", path, "", nil); w.Code != 404 {
			t.Fatalf("retired asset %s still available: %d", path, w.Code)
		}
	}
	for _, host := range []string{"0.0.0.0:80", "localhost:80", "127.0.0.1:0", "127.0.0.1:65536"} {
		if other, err := New(host, s.store); err == nil {
			other.Close()
			t.Errorf("accepted %s", host)
		}
	}
}

func TestScanAndExplore(t *testing.T) {
	s, root, _ := testServer(t)
	for _, body := range []string{`{"root":"relative"}`, `{"root":""}`, `{"root":"/tmp","extra":1}`, `{} {}`, strings.Repeat("x", 9000)} {
		if w := call(s, "POST", "/api/v1/scans", body, auth(s)); w.Code != 400 {
			t.Fatalf("invalid body: %d", w.Code)
		}
	}
	body, _ := json.Marshal(map[string]string{"root": root})
	w := call(s, "POST", "/api/v1/scans", string(body), auth(s))
	if w.Code != 202 {
		t.Fatalf("start: %d %s", w.Code, w.Body.String())
	}
	var job Scan
	if err := json.Unmarshal(w.Body.Bytes(), &job); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for job.Finished == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		w = call(s, "GET", "/api/v1/scans/"+job.ID, "", nil)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		if err := json.Unmarshal(w.Body.Bytes(), &job); err != nil {
			t.Fatal(err)
		}
	}
	if job.State != "completed" || job.SnapshotID == "" {
		t.Fatalf("job: %+v", job)
	}
	prefix := "/api/v1/snapshots/" + job.SnapshotID
	w = call(s, "GET", "/api/v1/snapshots", "", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), job.SnapshotID) {
		t.Fatal("snapshot missing")
	}
	w = call(s, "GET", prefix+"/nodes?kind=Function&limit=1", "", nil)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	var result struct {
		Nodes             []struct{ ID string }
		Total, NextOffset int
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || len(result.Nodes) != 1 || result.Total < 2 || result.NextOffset != 1 {
		t.Fatalf("search: %s %v", w.Body.String(), err)
	}
	id := result.Nodes[0].ID
	w = call(s, "GET", prefix+"/cycles?limit=1", "", nil)
	var cycles struct {
		Cycles            []json.RawMessage
		Total, NextOffset int
	}
	if err := json.Unmarshal(w.Body.Bytes(), &cycles); err != nil || w.Code != 200 || len(cycles.Cycles) > 1 || cycles.Total < 1 {
		t.Fatalf("cycles: %s %v", w.Body.String(), err)
	}
	for _, path := range []string{"/node?id=" + id, "/neighbors?node=" + id, "/impact?node=" + id, "/cycles"} {
		w = call(s, "GET", prefix+path, "", nil)
		if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	for _, path := range []string{"/nodes?limit=501", "/nodes?kind=Bad", "/neighbors?node=bad", "/impact?depth=-1", "/cycles?kind=BAD", "/cycles?limit=101", "/cycles?offset=-1"} {
		w = call(s, "GET", prefix+path, "", nil)
		if w.Code != 400 {
			t.Errorf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	if w := call(s, "GET", "/api/v1/snapshots/not-an-id/nodes", "", nil); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := call(s, "POST", "/api/v1/scans/"+job.ID+"/cancel", "{}", auth(s)); w.Code != 200 {
		t.Fatal(w.Code)
	}
	for name, want := range map[string]string{"a.ts": "import { b } from './b'; export function a() { return b(); }", "b.ts": "import { a } from './a'; export function b() { return a(); }"} {
		got, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || !bytes.Equal(got, []byte(want)) {
			t.Fatalf("source changed: %s", name)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 2 {
		t.Fatal("project was modified")
	}
}

func TestCancelAndShutdown(t *testing.T) {
	s, root, _ := testServer(t)
	// Exercise cancellation while a sizeable inventory is being discovered.
	for i := 0; i < 600; i++ {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%d.ts", i)), []byte("export const x = 1;"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	job, err := s.scans.start(root)
	if err != nil {
		t.Fatal(err)
	}
	s.scans.get(job.ID, true)
	s.Close()
	final, ok := s.scans.get(job.ID, false)
	if !ok || final.Finished == nil || (final.State != "cancelled" && final.State != "completed") {
		t.Fatalf("%+v", final)
	}
	if final.State == "cancelled" && final.SnapshotID != "" {
		t.Fatal("cancelled scan published a result")
	}
	if _, err := s.scans.start(root); err == nil {
		t.Fatal("started after shutdown")
	}
}

func TestRejectStoreInsideProject(t *testing.T) {
	s, root, _ := testServer(t)
	store, err := storage.Open(filepath.Join(root, "snapshots"))
	if err != nil {
		t.Fatal(err)
	}
	other, err := New(testHost, store)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err := other.scans.start(root); err == nil {
		t.Fatal("accepted store inside project")
	}
	_ = s
}
