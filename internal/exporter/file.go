package exporter

import (
	"fmt"
	"os"
	"path/filepath"

	"codeatlas/internal/scanner"
	"codeatlas/internal/snapshot"
)

// WriteFile creates a new export outside the analyzed project. Existing files
// are never overwritten. The parent directory must already exist.
func WriteFile(path string, snap snapshot.Snapshot, format string) error {
	if !ValidFormat(format) {
		return fmt.Errorf("formato desconocido %q", format)
	}
	if err := snapshot.Validate(snap); err != nil {
		return err
	}
	if err := scanner.ValidateDestination(snap.RootPath, path); err != nil {
		return err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(abs))
	if err != nil {
		return err
	}
	if err := scanner.ValidateDestination(snap.RootPath, filepath.Join(parent, filepath.Base(abs))); err != nil {
		return err
	}
	before, err := os.Stat(parent)
	if err != nil || !before.IsDir() {
		return fmt.Errorf("directorio de salida inválido")
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		return err
	}
	defer root.Close()
	after, err := root.Stat(".")
	if err != nil || !os.SameFile(before, after) {
		return fmt.Errorf("el directorio de salida cambió")
	}
	// Recheck the resolved parent against the opened handle before creating a file.
	resolved, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return err
	}
	if err := scanner.ValidateDestination(snap.RootPath, filepath.Join(resolved, filepath.Base(abs))); err != nil {
		return err
	}
	resolvedInfo, err := os.Stat(resolved)
	if err != nil || !os.SameFile(after, resolvedInfo) {
		return fmt.Errorf("el directorio de salida cambió")
	}
	name := filepath.Base(abs)
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	writeErr := Write(f, snap, format)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		_ = root.Remove(name)
		return writeErr
	}
	return nil
}
