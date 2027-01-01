// Package snapshot defines immutable, portable analysis captures.
package snapshot

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"codeatlas/internal/domain"
	"codeatlas/internal/graph"
	"codeatlas/internal/scanner"
)

const Version = "snapshot-v1"
const AnalyzerVersion = "tsjs-v1"

type Snapshot struct {
	SchemaVersion   string            `json:"schemaVersion"`
	ID              string            `json:"id"`
	CreatedAt       time.Time         `json:"createdAt"`
	RootID          string            `json:"rootId"`
	RootPath        string            `json:"rootPath"`
	AnalyzerVersion string            `json:"analyzerVersion"`
	GrammarVersions map[string]string `json:"grammarVersions"`
	Options         scanner.Options   `json:"options"`
	ConfigHash      string            `json:"configHash"`
	InventoryHash   string            `json:"inventoryHash"`
	Files           []scanner.File    `json:"files"`
	Graph           domain.Graph      `json:"graph"`
}

func digest(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// New captures the verified graph and inventory. Root identity is based on the
// canonical local path and is independent of Git.
func New(root string, options scanner.Options, inv scanner.Inventory, g domain.Graph) (Snapshot, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return Snapshot{}, err
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return Snapshot{}, err
	}
	key := filepath.Clean(abs)
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return Snapshot{}, err
	}
	effective, err := options.Effective()
	if err != nil {
		return Snapshot{}, err
	}
	configHash, err := digest(effective)
	if err != nil {
		return Snapshot{}, err
	}
	s := Snapshot{
		SchemaVersion: Version, ID: hex.EncodeToString(random[:]), CreatedAt: time.Now().UTC(),
		RootID: domain.ID("Root", key), RootPath: abs, AnalyzerVersion: AnalyzerVersion,
		GrammarVersions: map[string]string{"go-tree-sitter": "v0.25.0", "typescript": "v0.23.2", "javascript": "v0.23.1"},
		Options:         effective, ConfigHash: configHash, InventoryHash: inv.Hash,
		Files: append([]scanner.File{}, inv.Files...), Graph: g,
	}
	if err := Validate(s); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}

func ValidID(id string) bool {
	if len(id) != 32 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil && strings.ToLower(id) == id
}

// Validate checks graph invariants, manifest integrity and evidence bounds.
// Loading does not require the original project to still exist.
func Validate(s Snapshot) error {
	if s.SchemaVersion != Version {
		return fmt.Errorf("unsupported snapshot version %q", s.SchemaVersion)
	}
	rootHash := strings.TrimPrefix(s.RootID, "Root:")
	_, rootHashErr := hex.DecodeString(rootHash)
	if !ValidID(s.ID) || s.CreatedAt.IsZero() || !strings.HasPrefix(s.RootID, "Root:") || len(rootHash) != 64 || rootHashErr != nil || s.RootPath == "" || s.AnalyzerVersion == "" || len(s.GrammarVersions) == 0 {
		return fmt.Errorf("invalid snapshot metadata")
	}
	effective, err := s.Options.Effective()
	if err != nil {
		return err
	}
	configHash, err := digest(effective)
	if err != nil || configHash != s.ConfigHash {
		return fmt.Errorf("configuration hash mismatch")
	}
	invHash, err := digest(s.Files)
	if err != nil || invHash != s.InventoryHash {
		return fmt.Errorf("inventory hash mismatch")
	}
	files := map[string]scanner.File{}
	last := ""
	for _, f := range s.Files {
		switch f.Kind {
		case "typescript", "tsx", "javascript", "jsx", "tsconfig", "package":
		default:
			return fmt.Errorf("invalid file kind %q", f.Kind)
		}
		if f.Path == "." || !fs.ValidPath(f.Path) || strings.Contains(f.Path, `\`) || f.Size < 0 || f.Path <= last {
			return fmt.Errorf("invalid or unordered file path %q", f.Path)
		}
		raw, err := hex.DecodeString(f.SHA256)
		if err != nil || len(raw) != sha256.Size {
			return fmt.Errorf("invalid file hash for %q", f.Path)
		}
		files[f.Path] = f
		last = f.Path
	}
	if _, err := graph.New(s.Graph); err != nil {
		return fmt.Errorf("invalid graph: %w", err)
	}
	checkRange := func(path string, r domain.Range) error {
		f, ok := files[path]
		if !ok || r.StartByte < 0 || r.EndByte > int(f.Size) {
			return fmt.Errorf("range outside inventory file %q", path)
		}
		return nil
	}
	for _, n := range s.Graph.Nodes {
		if n.Path != "" {
			f, ok := files[n.Path]
			if !ok {
				return fmt.Errorf("node path not in inventory: %q", n.Path)
			}
			if n.Range != nil && n.Range.EndByte > int(f.Size) {
				return fmt.Errorf("node range outside file %q", n.Path)
			}
		}
	}
	for _, e := range s.Graph.Edges {
		for _, ev := range e.Evidence {
			if err := checkRange(ev.Path, ev.Range); err != nil {
				return err
			}
		}
	}
	return nil
}
