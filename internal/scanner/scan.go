package scanner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"codeatlas/internal/projectconfig"
)

var defaultExcluded = []string{
	".git", ".codeatlas", "node_modules", "dist", "build", "coverage",
	".next", ".turbo", "bin", "obj",
}

var errFileLimit = errors.New("file count limit reached")

// Discover inventories a directory without writing to it. Recoverable errors
// mark the inventory incomplete; cancellation returns an error and no result.
func Discover(ctx context.Context, rootPath string, options Options) (Inventory, error) {
	opts, err := options.normalized()
	if err != nil {
		return Inventory{}, err
	}
	if rootPath == "" {
		return Inventory{}, fmt.Errorf("root path is required")
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return Inventory{}, fmt.Errorf("open root: %w", err)
	}
	defer root.Close()

	excluded := make(map[string]bool)
	for _, name := range append(append([]string{}, defaultExcluded...), opts.ExcludeDirs...) {
		excluded[strings.ToLower(name)] = true
	}
	inv := Inventory{
		SchemaVersion: SchemaVersion, Complete: true,
		Files: []File{}, Projects: []Project{}, Diagnostics: []Diagnostic{},
	}
	diagnose := func(p, code, message string) {
		inv.Complete = false
		inv.Diagnostics = append(inv.Diagnostics, Diagnostic{Path: p, Code: code, Message: message})
	}
	count := 0
	err = fs.WalkDir(root.FS(), ".", func(p string, entry fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			if p == "." {
				return fmt.Errorf("read root: %w", walkErr)
			}
			diagnose(p, "inaccessible", "Cannot inspect directory or file")
			return nil
		}
		if p == "." {
			if !entry.IsDir() {
				return fmt.Errorf("root is not a directory")
			}
			return nil
		}
		if strings.Contains(p, `\`) {
			diagnose(p, "nonportable_path", "Backslashes in file names are unsupported")
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			diagnose(p, "symlink_skipped", "Symbolic link was not followed")
			return nil
		}
		if entry.IsDir() {
			if excluded[strings.ToLower(entry.Name())] {
				return fs.SkipDir
			}
			if err := checkComponents(root, p); err != nil {
				diagnose(p, "unsafe_path", "Directory path is no longer safe")
				return fs.SkipDir
			}
			return nil
		}
		kind := classify(p)
		if kind == "" {
			return nil
		}
		if count >= opts.MaxFiles {
			return errFileLimit
		}
		count++
		if !entry.Type().IsRegular() {
			diagnose(p, "not_regular", "Only regular files are read")
			return nil
		}
		isConfig := kind == "tsconfig" || kind == "package"
		record, data, readErr := readFile(ctx, root, p, kind, opts.MaxFileBytes, isConfig)
		if readErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			code := "read_error"
			switch {
			case errors.Is(readErr, errTooLarge):
				code = "file_too_large"
			case errors.Is(readErr, errChanged):
				code = "file_changed"
			case errors.Is(readErr, errUnsafe):
				code = "unsafe_path"
			}
			diagnose(p, code, "File could not be safely read")
			return nil
		}
		inv.Files = append(inv.Files, record)
		if isConfig {
			project, err := parseProject(p, kind, data)
			if err != nil {
				diagnose(p, "invalid_config", err.Error())
			} else {
				inv.Projects = append(inv.Projects, project)
			}
		}
		return nil
	})
	if errors.Is(err, errFileLimit) {
		diagnose(".", "file_limit", "Maximum number of eligible files reached")
	} else if err != nil {
		return Inventory{}, err
	}
	sort.Slice(inv.Files, func(i, j int) bool { return inv.Files[i].Path < inv.Files[j].Path })
	sort.Slice(inv.Projects, func(i, j int) bool { return inv.Projects[i].Path < inv.Projects[j].Path })
	sort.Slice(inv.Diagnostics, func(i, j int) bool {
		a, b := inv.Diagnostics[i], inv.Diagnostics[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Code < b.Code
	})
	// Only the ordered file inventory contributes to this hash.
	encoded, err := json.Marshal(inv.Files)
	if err != nil {
		return Inventory{}, err
	}
	sum := sha256.Sum256(encoded)
	inv.Hash = hex.EncodeToString(sum[:])
	return inv, nil
}

func classify(p string) string {
	name := strings.ToLower(path.Base(p))
	if name == "package.json" {
		return "package"
	}
	if name == "tsconfig.json" || (strings.HasPrefix(name, "tsconfig.") && strings.HasSuffix(name, ".json")) {
		return "tsconfig"
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".ts", ".mts", ".cts":
		return "typescript"
	case ".tsx":
		return "tsx"
	case ".js", ".mjs", ".cjs":
		return "javascript"
	case ".jsx":
		return "jsx"
	}
	return ""
}

func parseProject(p, kind string, data []byte) (Project, error) {
	project := Project{Path: p, Kind: kind}
	if kind == "tsconfig" {
		cfg, extends, err := projectconfig.ParseTSConfig(data)
		if err != nil {
			return Project{}, fmt.Errorf("Invalid tsconfig: %w", err)
		}
		project.Extends = extends
		project.BaseURL = cfg.CompilerOptions.BaseURL
		project.Paths = cfg.CompilerOptions.Paths
		for _, ref := range cfg.References {
			project.References = append(project.References, ref.Path)
		}
	} else {
		pkg, err := projectconfig.ParsePackage(data)
		if err != nil {
			return Project{}, fmt.Errorf("Invalid package.json: %w", err)
		}
		project.Name = pkg.Name
		project.Dependencies = make(map[string]string)
		// Later sections take precedence if a name appears more than once.
		for _, deps := range []map[string]string{pkg.DevDependencies, pkg.PeerDependencies, pkg.Dependencies, pkg.OptionalDependencies} {
			for name, version := range deps {
				project.Dependencies[name] = version
			}
		}
	}
	return project, nil
}

var (
	errTooLarge = errors.New("file too large")
	errChanged  = errors.New("file changed during read")
	errUnsafe   = errors.New("unsafe path")
)

// checkComponents rejects links observed along the path. os.Root provides
// confinement even if a path changes between this check and Open.
func checkComponents(root *os.Root, p string) error {
	if !fs.ValidPath(p) || p == "." {
		return errUnsafe
	}
	parts := strings.Split(p, "/")
	for i := range parts {
		info, err := root.Lstat(strings.Join(parts[:i+1], "/"))
		if err != nil || info.Mode()&fs.ModeSymlink != 0 {
			return errUnsafe
		}
	}
	return nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func readFile(ctx context.Context, root *os.Root, p, kind string, max int64, keep bool) (File, []byte, error) {
	if err := checkComponents(root, p); err != nil {
		return File{}, nil, err
	}
	before, err := root.Lstat(p)
	if err != nil || !before.Mode().IsRegular() {
		return File{}, nil, errUnsafe
	}
	if before.Size() > max {
		return File{}, nil, errTooLarge
	}
	f, err := root.Open(p)
	if err != nil {
		return File{}, nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		return File{}, nil, errChanged
	}
	hash := sha256.New()
	var buf bytes.Buffer
	var writer io.Writer = hash
	if keep {
		writer = io.MultiWriter(hash, &buf)
	}
	size, err := io.Copy(writer, io.LimitReader(contextReader{ctx, f}, max+1))
	if err != nil {
		return File{}, nil, err
	}
	if size > max {
		return File{}, nil, errTooLarge
	}
	after, err := f.Stat()
	if err != nil || size != before.Size() || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		return File{}, nil, errChanged
	}
	return File{Path: p, Kind: kind, Size: size, SHA256: hex.EncodeToString(hash.Sum(nil))}, buf.Bytes(), nil
}

// ReadVerified reads an inventoried file within an already opened root and
// rejects content that changed after discovery.
func ReadVerified(ctx context.Context, root *os.Root, file File) ([]byte, error) {
	if file.Size < 0 || file.Size > 64<<20 {
		return nil, errTooLarge
	}
	actual, data, err := readFile(ctx, root, file.Path, file.Kind, file.Size, true)
	if err != nil {
		return nil, err
	}
	if actual.Size != file.Size || actual.SHA256 != file.SHA256 {
		return nil, errChanged
	}
	return data, nil
}
