package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"codeatlas/internal/application"
	"codeatlas/internal/architecture"
	"codeatlas/internal/scanner"
	"codeatlas/internal/storage"
)

func TestArchitectureCommand(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.ts"), []byte("export function a() {}"), 0600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	store, err := storage.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := application.Capture(context.Background(), root, scanner.Options{}, store)
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runArchitecture(context.Background(), []string{"--store", dir, snap.ID}, &out, &errOut); code != 0 {
		t.Fatal(code, errOut.String())
	}
	var p architecture.Projection
	if err := json.Unmarshal(out.Bytes(), &p); err != nil || p.SchemaVersion != architecture.Version || p.SnapshotID != snap.ID {
		t.Fatal(err, out.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runArchitecture(context.Background(), []string{"--depth", "9", snap.ID}, &out, &errOut); code != 2 {
		t.Fatal(code)
	}
}
