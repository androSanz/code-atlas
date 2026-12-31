package storage_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"codeatlas/internal/application"
	"codeatlas/internal/scanner"
	"codeatlas/internal/snapshot"
	"codeatlas/internal/storage"
)

func setup(t *testing.T) (string, *storage.Store) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.ts"), []byte("export function a() {}"), 0644); err != nil {
		t.Fatal(err)
	}
	store, err := storage.Open(filepath.Join(t.TempDir(), "store"))
	if err != nil {
		t.Fatal(err)
	}
	return root, store
}

func TestCaptureRoundTripAndImmutable(t *testing.T) {
	root, store := setup(t)
	list, err := store.List()
	if err != nil || len(list.Snapshots) != 0 {
		t.Fatalf("empty list: %+v, %v", list, err)
	}
	if _, err := os.Stat(store.Path()); !os.IsNotExist(err) {
		t.Fatal("listing created store")
	}
	snap, err := application.Capture(context.Background(), root, scanner.Options{}, store)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(snap.ID)
	if err != nil || loaded.ID != snap.ID || len(loaded.Graph.Nodes) != len(snap.Graph.Nodes) || loaded.ConfigHash != snap.ConfigHash {
		t.Fatalf("load: %+v, %v", loaded, err)
	}
	if err := store.Save(context.Background(), snap); err == nil {
		t.Fatal("overwrote immutable snapshot")
	}
	list, err = store.List()
	if err != nil || len(list.Snapshots) != 1 || len(list.Issues) != 0 {
		t.Fatalf("list: %+v, %v", list, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != "a.ts" {
		t.Fatal("project was modified")
	}
	if _, err := store.Load("../escape"); err == nil {
		t.Fatal("accepted invalid ID")
	}
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(snap.ID); err != nil {
		t.Fatalf("load requires source directory: %v", err)
	}
}

func TestInterruptedCorruptAndConcurrent(t *testing.T) {
	root, store := setup(t)
	snap, err := application.Capture(context.Background(), root, scanner.Options{}, store)
	if err != nil {
		t.Fatal(err)
	}
	// An interrupted publication has no final file.
	orphan := "00000000000000000000000000000000"
	if err := os.Mkdir(filepath.Join(store.Path(), orphan), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.Path(), orphan, ".pending"), []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	list, err := store.List()
	if err != nil || len(list.Snapshots) != 1 || len(list.Issues) != 1 {
		t.Fatalf("interrupted list: %+v, %v", list, err)
	}
	// Concurrent writers cannot replace a reserved ID.
	snap.ID = "11111111111111111111111111111111"
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); results <- store.Save(context.Background(), snap) }()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected one successful writer, got %d", success)
	}
	file := filepath.Join(store.Path(), snap.ID, "snapshot.json.gz")
	if err := os.WriteFile(file, []byte("corrupted"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(snap.ID); err == nil {
		t.Fatal("accepted corrupted gzip")
	}
	list, err = store.List()
	if err != nil || len(list.Snapshots) != 1 || len(list.Issues) != 2 {
		t.Fatalf("corrupt list: %+v, %v", list, err)
	}
}

func TestRejectProjectStoreAndCancellation(t *testing.T) {
	root, _ := setup(t)
	inside, err := storage.Open(filepath.Join(root, ".codeatlas", "snapshots"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := application.Capture(context.Background(), root, scanner.Options{}, inside); err == nil {
		t.Fatal("accepted store inside project")
	}
	if _, err := os.Stat(filepath.Join(root, ".codeatlas")); !os.IsNotExist(err) {
		t.Fatal("created files in project")
	}
	store, err := storage.Open(filepath.Join(t.TempDir(), "store"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := application.Capture(ctx, root, scanner.Options{}, store); err == nil {
		t.Fatal("expected cancellation")
	}
	if _, err := os.Stat(store.Path()); !os.IsNotExist(err) {
		t.Fatal("cancelled capture created store")
	}
}

func TestSnapshotValidation(t *testing.T) {
	root, store := setup(t)
	snap, err := application.Capture(context.Background(), root, scanner.Options{}, store)
	if err != nil {
		t.Fatal(err)
	}
	bad := snap
	bad.ConfigHash = "bad"
	if snapshot.Validate(bad) == nil {
		t.Fatal("accepted invalid config hash")
	}
	bad = snap
	bad.InventoryHash = "bad"
	if snapshot.Validate(bad) == nil {
		t.Fatal("accepted invalid inventory hash")
	}
	bad = snap
	bad.Files = append([]scanner.File{}, snap.Files...)
	bad.Files[0].Size = 0
	if snapshot.Validate(bad) == nil {
		t.Fatal("accepted changed manifest")
	}
}

func TestPartialCaptureAndEffectiveOptions(t *testing.T) {
	root, store := setup(t)
	if err := os.WriteFile(filepath.Join(root, "broken.ts"), []byte("export class Broken extends {"), 0644); err != nil {
		t.Fatal(err)
	}
	first, err := application.Capture(context.Background(), root, scanner.Options{}, store)
	if err != nil {
		t.Fatal(err)
	}
	if first.Graph.Complete {
		t.Fatal("expected partial graph")
	}
	second, err := application.Capture(context.Background(), root, scanner.Options{ExcludeDirs: []string{"NODE_MODULES", "node_modules"}}, store)
	if err != nil {
		t.Fatal(err)
	}
	if first.ConfigHash != second.ConfigHash || first.RootID != second.RootID || first.ID == second.ID {
		t.Fatal("effective options or identity are inconsistent")
	}
}

func TestChecksumRejectsModifiedPayload(t *testing.T) {
	root, store := setup(t)
	snap, err := application.Capture(context.Background(), root, scanner.Options{}, store)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(store.Path(), snap.ID, "snapshot.json.gz")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(gz)
	if err != nil {
		t.Fatal(err)
	}
	_ = gz.Close()
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatal(err)
	}
	envelope["sha256"] = json.RawMessage(`"incorrect"`)
	body, err = json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, compressed.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(snap.ID); err == nil {
		t.Fatal("accepted invalid checksum")
	}
}
