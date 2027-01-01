package annotations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"codeatlas/internal/scanner"
)

const MaxBytes = 8 << 20

func Read(filename string) (Sidecar, error) {
	f, err := os.Open(filename)
	if err != nil {
		return Sidecar{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return Sidecar{}, err
	}
	if len(data) > MaxBytes {
		return Sidecar{}, fmt.Errorf("sidecar too large")
	}
	var s Sidecar
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&s); err != nil {
		return Sidecar{}, err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Sidecar{}, fmt.Errorf("invalid trailing sidecar data")
	}
	return s, nil
}

// Write creates a new portable document outside the analyzed project.
func Write(filename, project string, s Sidecar) error {
	if err := scanner.ValidateDestination(project, filename); err != nil {
		return err
	}
	abs, err := filepath.Abs(filename)
	if err != nil {
		return err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(abs))
	if err != nil {
		return err
	}
	if err := scanner.ValidateDestination(project, filepath.Join(parent, filepath.Base(abs))); err != nil {
		return err
	}
	before, err := os.Stat(parent)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		return err
	}
	defer root.Close()
	after, err := root.Stat(".")
	if err != nil || !os.SameFile(before, after) {
		return fmt.Errorf("output directory changed")
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if len(data) > MaxBytes {
		return fmt.Errorf("sidecar too large")
	}
	name := filepath.Base(abs)
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = root.Remove(name)
	}
	return err
}
