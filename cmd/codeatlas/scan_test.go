package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"codeatlas/internal/scanner"
)

func TestScanCLI(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.ts"), []byte("export const a = 1"), 0644); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if code := run([]string{"scan", root}, &out, &stderr); code != 0 {
		t.Fatalf("scan exit %d: %s", code, &stderr)
	}
	var inventory scanner.Inventory
	if err := json.Unmarshal(out.Bytes(), &inventory); err != nil || len(inventory.Files) != 1 {
		t.Fatalf("invalid inventory: %s, %v", &out, err)
	}
	out.Reset()
	stderr.Reset()
	if code := run([]string{"scan", "--max-file-bytes", "1", root}, &out, &stderr); code != 3 {
		t.Fatalf("expected partial exit 3, got %d: %s", code, &stderr)
	}
	if code := run([]string{"scan"}, &out, &stderr); code != 2 {
		t.Fatalf("expected usage exit 2, got %d", code)
	}
	if code := run([]string{"scan", "--max-files", "-1", root}, &out, &stderr); code != 2 {
		t.Fatalf("expected invalid options exit 2, got %d", code)
	}
}
