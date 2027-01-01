// Package storage persists immutable snapshots in a local directory.
package storage

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"

	"codeatlas/internal/scanner"
	"codeatlas/internal/snapshot"
)

const maxPayload = 512 << 20
const snapshotFile = "snapshot.json.gz"

type Store struct{ dir string }

type envelope struct {
	SHA256   string          `json:"sha256"`
	Snapshot json.RawMessage `json:"snapshot"`
}

type Summary struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	RootID    string    `json:"rootId"`
	RootPath  string    `json:"rootPath"`
	Complete  bool      `json:"complete"`
	NodeCount int       `json:"nodeCount"`
	EdgeCount int       `json:"edgeCount"`
}

type Issue struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

type Listing struct {
	Snapshots []Summary `json:"snapshots"`
	Issues    []Issue   `json:"issues"`
}

// Open selects a store without creating it. An empty path uses the user's
// local application data directory.
func Open(dir string) (*Store, error) {
	if dir == "" {
		base, err := userDataDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(base, "codeatlas", "snapshots")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	return &Store{dir: abs}, nil
}

func userDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if dir := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(dir) {
			return dir, nil
		}
	case "linux":
		if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
			return dir, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share"), nil
	}
	return os.UserConfigDir()
}

func (s *Store) Path() string { return s.dir }

// Save publishes a snapshot only after its compressed file has been synced.
// A unique directory reserves the ID and prevents overwriting prior captures.
func (s *Store) Save(ctx context.Context, snap snapshot.Snapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := snapshot.Validate(snap); err != nil {
		return err
	}
	if err := scanner.ValidateDestination(snap.RootPath, s.dir); err != nil {
		return err
	}
	if err := scanner.ValidateDestination(snap.RootPath, filepath.Join(s.dir, snap.ID)); err != nil {
		return err
	}
	payload, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	if len(payload) > maxPayload {
		return fmt.Errorf("snapshot exceeds size limit")
	}
	sum := sha256.Sum256(payload)
	body, err := json.Marshal(envelope{SHA256: hex.EncodeToString(sum[:]), Snapshot: payload})
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := openWritableStore(snap.RootPath, s.dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.Mkdir(snap.ID, 0700); err != nil {
		return fmt.Errorf("reserve snapshot ID: %w", err)
	}
	pending := snap.ID + "/.pending"
	final := snap.ID + "/" + snapshotFile
	published := false
	defer func() {
		if !published {
			_ = root.Remove(pending)
			_ = root.Remove(snap.ID)
		}
	}()
	f, err := root.OpenFile(pending, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	gz := gzip.NewWriter(f)
	_, writeErr := io.Copy(gz, contextReader{ctx, bytes.NewReader(body)})
	closeGzipErr := gz.Close()
	syncErr := f.Sync()
	closeErr := f.Close()
	for _, err := range []error{writeErr, closeGzipErr, syncErr, closeErr} {
		if err != nil {
			return fmt.Errorf("write snapshot: %w", err)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := root.Rename(pending, final); err != nil {
		return fmt.Errorf("publish snapshot: %w", err)
	}
	published = true
	// Directory sync is best effort on platforms that do not support it.
	if dir, err := root.Open(snap.ID); err == nil {
		_ = dir.Sync()
		_ = dir.Close()
	}
	return nil
}

// Create missing directories through rooted handles. Existing symlinks are
// resolved before opening the ancestor, and new components must be directories.
func openWritableStore(project, destination string) (*os.Root, error) {
	if err := scanner.ValidateDestination(project, destination); err != nil {
		return nil, err
	}
	ancestor := destination
	var tail []string
	for {
		resolved, err := filepath.EvalSymlinks(ancestor)
		if err == nil {
			ancestor = resolved
			break
		}
		if !os.IsNotExist(err) {
			return nil, err
		}
		if _, e := os.Lstat(ancestor); e == nil || !os.IsNotExist(e) {
			return nil, fmt.Errorf("unresolvable store path")
		}
		parent := filepath.Dir(ancestor)
		if parent == ancestor {
			return nil, err
		}
		tail = append(tail, filepath.Base(ancestor))
		ancestor = parent
	}
	info, err := os.Stat(ancestor)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("store ancestor is not a directory")
	}
	root, err := os.OpenRoot(ancestor)
	if err != nil {
		return nil, err
	}
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		root.Close()
		return nil, fmt.Errorf("store ancestor changed")
	}
	current := ancestor
	for i := len(tail) - 1; i >= 0; i-- {
		part := tail[i]
		current = filepath.Join(current, part)
		if err := scanner.ValidateDestination(project, current); err != nil {
			root.Close()
			return nil, err
		}
		if err := root.Mkdir(part, 0700); err != nil && !os.IsExist(err) {
			root.Close()
			return nil, err
		}
		before, err := root.Lstat(part)
		if err != nil || !before.IsDir() || before.Mode()&os.ModeSymlink != 0 {
			root.Close()
			return nil, fmt.Errorf("unsafe store directory")
		}
		child, err := root.OpenRoot(part)
		if err != nil {
			root.Close()
			return nil, err
		}
		after, err := child.Stat(".")
		if err != nil || !os.SameFile(before, after) {
			child.Close()
			root.Close()
			return nil, fmt.Errorf("store directory changed")
		}
		root.Close()
		root = child
	}
	return root, nil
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

func decodeStrict(data []byte, target any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("trailing JSON data")
	}
	return nil
}

// Load verifies the compressed payload, checksum and graph invariants.
func (s *Store) Load(id string) (snapshot.Snapshot, error) {
	if !snapshot.ValidID(id) {
		return snapshot.Snapshot{}, fmt.Errorf("invalid snapshot ID")
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	defer root.Close()
	return load(root, id)
}

func load(root *os.Root, id string) (snapshot.Snapshot, error) {
	dir, err := root.Lstat(id)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	if !dir.IsDir() || dir.Mode()&os.ModeSymlink != 0 {
		return snapshot.Snapshot{}, fmt.Errorf("invalid snapshot directory")
	}
	name := id + "/" + snapshotFile
	before, err := root.Lstat(name)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	if !before.Mode().IsRegular() || before.Size() > maxPayload+(2<<20) {
		return snapshot.Snapshot{}, fmt.Errorf("invalid snapshot file")
	}
	f, err := root.Open(name)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	defer f.Close()
	after, err := f.Stat()
	if err != nil || !os.SameFile(before, after) {
		return snapshot.Snapshot{}, fmt.Errorf("snapshot file changed")
	}
	gz, err := gzip.NewReader(f)
	if err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("invalid gzip: %w", err)
	}
	defer gz.Close()
	data, err := io.ReadAll(io.LimitReader(gz, maxPayload+1025))
	if err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("read snapshot: %w", err)
	}
	if len(data) > maxPayload+1024 {
		return snapshot.Snapshot{}, fmt.Errorf("snapshot exceeds size limit")
	}
	var env envelope
	if err := decodeStrict(data, &env); err != nil {
		return snapshot.Snapshot{}, err
	}
	sum := sha256.Sum256(env.Snapshot)
	if env.SHA256 != hex.EncodeToString(sum[:]) {
		return snapshot.Snapshot{}, fmt.Errorf("snapshot checksum mismatch")
	}
	var snap snapshot.Snapshot
	if err := decodeStrict(env.Snapshot, &snap); err != nil {
		return snapshot.Snapshot{}, err
	}
	if snap.ID != id {
		return snapshot.Snapshot{}, fmt.Errorf("snapshot ID mismatch")
	}
	if err := snapshot.Validate(snap); err != nil {
		return snapshot.Snapshot{}, err
	}
	return snap, nil
}

// List reconstructs the index from published snapshots. Damaged or interrupted
// entries are reported separately and do not hide healthy snapshots.
func (s *Store) List() (Listing, error) {
	result := Listing{Snapshots: []Summary{}, Issues: []Issue{}}
	root, err := os.OpenRoot(s.dir)
	if os.IsNotExist(err) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return result, err
	}
	entries, err := dir.ReadDir(-1)
	_ = dir.Close()
	if err != nil {
		return result, err
	}
	for _, entry := range entries {
		id := entry.Name()
		if !snapshot.ValidID(id) {
			continue
		}
		snap, err := load(root, id)
		if err != nil {
			result.Issues = append(result.Issues, Issue{ID: id, Message: err.Error()})
			continue
		}
		result.Snapshots = append(result.Snapshots, Summary{ID: id, CreatedAt: snap.CreatedAt, RootID: snap.RootID, RootPath: snap.RootPath, Complete: snap.Graph.Complete, NodeCount: len(snap.Graph.Nodes), EdgeCount: len(snap.Graph.Edges)})
	}
	sort.Slice(result.Snapshots, func(i, j int) bool {
		a, b := result.Snapshots[i], result.Snapshots[j]
		if a.CreatedAt.Equal(b.CreatedAt) {
			return a.ID < b.ID
		}
		return a.CreatedAt.After(b.CreatedAt)
	})
	sort.Slice(result.Issues, func(i, j int) bool { return result.Issues[i].ID < result.Issues[j].ID })
	return result, nil
}

// ValidateFor checks that the store is outside the analyzed project.
func (s *Store) ValidateFor(root string) error {
	return scanner.ValidateDestination(root, s.dir)
}
