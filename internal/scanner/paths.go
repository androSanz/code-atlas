package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func containsSeparator(name string) bool {
	return strings.ContainsAny(name, `/\`)
}

// ValidateDestination rejects writes inside the analyzed tree, including paths
// through existing symlinks. It must be rechecked immediately before writing.
func ValidateDestination(root, destination string) error {
	if root == "" || destination == "" {
		return fmt.Errorf("root and destination are required")
	}
	rootPath, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	rootPath, err = filepath.EvalSymlinks(rootPath)
	if err != nil {
		return err
	}
	dest, err := filepath.Abs(destination)
	if err != nil {
		return err
	}
	var tail []string
	for {
		resolved, err := filepath.EvalSymlinks(dest)
		if err == nil {
			dest = resolved
			break
		}
		if !os.IsNotExist(err) {
			return err
		}
		// A dangling symlink must not be treated as a nonexistent directory.
		if _, statErr := os.Lstat(dest); statErr == nil || !os.IsNotExist(statErr) {
			return fmt.Errorf("cannot resolve destination %q", dest)
		}
		parent := filepath.Dir(dest)
		if parent == dest {
			return err
		}
		tail = append(tail, filepath.Base(dest))
		dest = parent
	}
	for i := len(tail) - 1; i >= 0; i-- {
		dest = filepath.Join(dest, tail[i])
	}
	rel, err := filepath.Rel(rootPath, dest)
	if err != nil {
		// Different volumes cannot be inside the root.
		if !strings.EqualFold(filepath.VolumeName(rootPath), filepath.VolumeName(dest)) {
			return nil
		}
		return err
	}
	if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return fmt.Errorf("destination must be outside the analyzed root")
	}
	return nil
}
