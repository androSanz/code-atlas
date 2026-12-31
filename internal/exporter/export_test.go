package exporter

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"codeatlas/internal/domain"
	"codeatlas/internal/graph"
	"codeatlas/internal/scanner"
	"codeatlas/internal/snapshot"
)

func fixture(t *testing.T) snapshot.Snapshot {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.ts"), []byte("export const a = 1;\n"), 0600); err != nil {
		t.Fatal(err)
	}
	inv, err := scanner.Discover(context.Background(), root, scanner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ev := domain.Evidence{Path: "a.ts", Range: domain.Range{StartLine: 1, StartColumn: 1, EndLine: 1, EndColumn: 2, EndByte: 1}, Detector: "test", RuleVersion: "1", Basis: "syntax", Reason: "quote \" and newline\n"}
	g := domain.Graph{SchemaVersion: domain.GraphVersion, Complete: true,
		Nodes: []domain.Node{{ID: "a", Kind: "File", Name: "a \"<&\\\n雪"}, {ID: "b", Kind: "Function", Name: "end"}},
		Edges: []domain.Edge{
			{ID: "e1", Source: "a", Target: "b", Kind: "CALLS", Resolution: "confirmed", Confidence: "high", Evidence: []domain.Evidence{ev}},
			{ID: "e2", Source: "a", Kind: "IMPORTS", Resolution: "unresolved", Confidence: "unknown", Reference: "\"] --> evil[\n", Evidence: []domain.Evidence{ev}},
		}, Diagnostics: []domain.Diagnostic{}}
	s, err := snapshot.New(root, scanner.Options{}, inv, g)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestFormats(t *testing.T) {
	s := fixture(t)
	for _, format := range []string{"json", "graphml", "dot", "mermaid"} {
		var first, second bytes.Buffer
		if err := Write(&first, s, format); err != nil {
			t.Fatal(format, err)
		}
		if err := Write(&second, s, format); err != nil || first.String() != second.String() {
			t.Fatal(format, "not deterministic", err)
		}
		if err := Write(brokenWriter{}, s, format); err == nil {
			t.Fatal(format, "writer error lost")
		}
		switch format {
		case "json":
			var g domain.Graph
			if err := json.Unmarshal(first.Bytes(), &g); err != nil {
				t.Fatal(err)
			}
			if _, err := graph.New(g); err != nil || len(g.Edges) != 2 {
				t.Fatal(err)
			}
		case "graphml":
			var doc xmlDocument
			if err := xml.Unmarshal(first.Bytes(), &doc); err != nil {
				t.Fatal(err)
			}
			if doc.XMLName.Space != "http://graphml.graphdrawing.org/xmlns" || len(doc.Keys) == 0 || len(doc.Graph.Nodes) != 3 || len(doc.Graph.Edges) != 2 || doc.Graph.Directed != "directed" {
				t.Fatalf("%+v", doc)
			}
			ids := map[string]bool{}
			for _, n := range doc.Graph.Nodes {
				if ids[n.ID] {
					t.Fatal("duplicate node")
				}
				ids[n.ID] = true
			}
			for _, e := range doc.Graph.Edges {
				if !ids[e.Source] || !ids[e.Target] {
					t.Fatal("missing endpoint")
				}
			}
			if !strings.Contains(first.String(), "UnresolvedReference") || !strings.Contains(first.String(), "evidence") {
				t.Fatal("missing metadata")
			}
		case "dot":
			lines := strings.Split(strings.TrimSpace(first.String()), "\n")
			if lines[0] != "digraph CodeAtlas {" || lines[len(lines)-1] != "}" {
				t.Fatal(first.String())
			}
			re := regexp.MustCompile(`^  (n[0-9]+|u[0-9]+) -> (n[0-9]+|u[0-9]+) \[label="[^"]*", tooltip=".*"\];$`)
			edges := 0
			for _, line := range lines {
				if strings.Contains(line, " -> ") {
					if !re.MatchString(line) {
						t.Fatal(line)
					}
					edges++
				}
			}
			if edges != 2 {
				t.Fatal(first.String())
			}
		case "mermaid":
			lines := strings.Split(strings.TrimSpace(first.String()), "\n")
			if lines[0] != "flowchart TD" {
				t.Fatal(first.String())
			}
			node := regexp.MustCompile(`^  [nu][0-9]+\["[a-zA-Z0-9 #;]*"\]$`)
			edge := regexp.MustCompile(`^  n[0-9]+ -->\|"[a-zA-Z0-9 #;]+"\| [nu][0-9]+$`)
			for _, line := range lines[1:] {
				if strings.HasPrefix(line, "  %%") {
					continue
				}
				if !node.MatchString(line) && !edge.MatchString(line) {
					t.Fatal(line)
				}
			}
			if strings.Contains(first.String(), "evil[") {
				t.Fatal("unescaped label")
			}
		}
	}
	if err := Write(&bytes.Buffer{}, s, "bad"); err == nil {
		t.Fatal("invalid format")
	}
}

func TestWriteFileSafety(t *testing.T) {
	s := fixture(t)
	if err := WriteFile(filepath.Join(s.RootPath, "export.json"), s, "json"); err == nil {
		t.Fatal("wrote to project")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "export.json")
	if err := WriteFile(path, s, "json"); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, s, "dot"); err == nil {
		t.Fatal("overwrote file")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(original, after) {
		t.Fatal("file changed")
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(s.RootPath, link); err == nil {
		if err := WriteFile(filepath.Join(link, "escape.json"), s, "json"); err == nil {
			t.Fatal("followed link into project")
		}
	}
}
