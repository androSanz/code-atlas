// Package domain defines the portable structural analysis model.
package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

const GraphVersion = "graph-v1"

// Range uses half-open UTF-8 byte offsets and one-based lines and byte columns.
type Range struct {
	StartByte   int `json:"startByte"`
	EndByte     int `json:"endByte"`
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn"`
	EndLine     int `json:"endLine"`
	EndColumn   int `json:"endColumn"`
}

type Node struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Name          string `json:"name"`
	QualifiedName string `json:"qualifiedName"`
	Language      string `json:"language,omitempty"`
	Path          string `json:"path,omitempty"`
	Range         *Range `json:"range,omitempty"`
}

// SyntaxContext describes lexical control syntax around a reference.
type SyntaxContext struct {
	Kind  string `json:"kind"`
	Range Range  `json:"range"`
}
type Evidence struct {
	Context     []SyntaxContext `json:"context,omitempty"`
	Path        string          `json:"path"`
	Range       Range           `json:"range"`
	Detector    string          `json:"detector"`
	RuleVersion string          `json:"ruleVersion"`
	Basis       string          `json:"basis"`
	Reason      string          `json:"reason"`
}

type Edge struct {
	ID         string     `json:"id"`
	Source     string     `json:"source"`
	Target     string     `json:"target,omitempty"`
	Kind       string     `json:"kind"`
	Resolution string     `json:"resolution"`
	Confidence string     `json:"confidence"`
	Reference  string     `json:"reference,omitempty"`
	Evidence   []Evidence `json:"evidence"`
}

type Diagnostic struct {
	Path    string `json:"path"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Graph struct {
	SchemaVersion string       `json:"schemaVersion"`
	Complete      bool         `json:"complete"`
	Nodes         []Node       `json:"nodes"`
	Edges         []Edge       `json:"edges"`
	Diagnostics   []Diagnostic `json:"diagnostics"`
}

// ID hashes an unambiguous, versioned sequence of identity components.
func ID(kind string, parts ...string) string {
	data, _ := json.Marshal(append([]string{"id-v1", kind}, parts...))
	sum := sha256.Sum256(data)
	return kind + ":" + hex.EncodeToString(sum[:])
}
