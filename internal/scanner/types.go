// Package scanner discovers source files without executing or modifying projects.
package scanner

import (
	"fmt"
	"sort"
	"strings"
)

const SchemaVersion = "inventory-v1"

type Options struct {
	ExcludeDirs  []string `json:"excludeDirs,omitempty"`
	MaxFiles     int      `json:"maxFiles,omitempty"`
	MaxFileBytes int64    `json:"maxFileBytes,omitempty"`
}

// Validate checks the configured limits and exclusion names.
func (o Options) Validate() error {
	_, err := o.normalized()
	return err
}

func (o Options) normalized() (Options, error) {
	if o.MaxFiles == 0 {
		o.MaxFiles = 100000
	}
	if o.MaxFileBytes == 0 {
		o.MaxFileBytes = 8 << 20
	}
	if o.MaxFiles < 1 || o.MaxFiles > 1000000 || o.MaxFileBytes < 1 || o.MaxFileBytes > 64<<20 {
		return Options{}, fmt.Errorf("maxFiles must be 1..1000000 and maxFileBytes must be 1..67108864")
	}
	for _, name := range o.ExcludeDirs {
		if name == "" || name == "." || name == ".." || containsSeparator(name) {
			return Options{}, fmt.Errorf("invalid excluded directory name %q", name)
		}
	}
	return o, nil
}

type File struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Diagnostic struct {
	Path    string `json:"path"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Inventory struct {
	SchemaVersion string       `json:"schemaVersion"`
	Complete      bool         `json:"complete"`
	Files         []File       `json:"files"`
	Projects      []Project    `json:"projects"`
	Diagnostics   []Diagnostic `json:"diagnostics"`
	Hash          string       `json:"hash"`
}

// Project describes a declarative project marker, never an evaluated build.
type Project struct {
	Path         string              `json:"path"`
	Kind         string              `json:"kind"`
	Name         string              `json:"name,omitempty"`
	Extends      []string            `json:"extends,omitempty"`
	References   []string            `json:"references,omitempty"`
	BaseURL      string              `json:"baseUrl,omitempty"`
	Paths        map[string][]string `json:"paths,omitempty"`
	Dependencies map[string]string   `json:"dependencies,omitempty"`
}

// Effective returns canonical options including defaults for snapshot provenance.
func (o Options) Effective() (Options, error) {
	n, err := o.normalized()
	if err != nil {
		return Options{}, err
	}
	seen := map[string]bool{}
	for _, dir := range append(append([]string{}, defaultExcluded...), n.ExcludeDirs...) {
		seen[strings.ToLower(dir)] = true
	}
	n.ExcludeDirs = make([]string, 0, len(seen))
	for dir := range seen {
		n.ExcludeDirs = append(n.ExcludeDirs, dir)
	}
	sort.Strings(n.ExcludeDirs)
	return n, nil
}
