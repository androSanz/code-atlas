// Package exporter renders complete validated snapshots in portable formats.
package exporter

import (
	"bufio"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"

	"codeatlas/internal/domain"
	"codeatlas/internal/snapshot"
)

func ValidFormat(format string) bool {
	switch format {
	case "json", "graphml", "dot", "mermaid":
		return true
	}
	return false
}

// Write emits the full graph. Synthetic endpoints are used only in formats
// requiring an endpoint for unresolved relationships.
func Write(w io.Writer, snap snapshot.Snapshot, format string) error {
	if !ValidFormat(format) {
		return fmt.Errorf("formato desconocido %q", format)
	}
	if err := snapshot.Validate(snap); err != nil {
		return err
	}
	g := snap.Graph
	g.Nodes = append([]domain.Node{}, g.Nodes...)
	g.Edges = append([]domain.Edge{}, g.Edges...)
	sort.Slice(g.Nodes, func(i, j int) bool { return g.Nodes[i].ID < g.Nodes[j].ID })
	sort.Slice(g.Edges, func(i, j int) bool { return g.Edges[i].ID < g.Edges[j].ID })
	if format == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(g)
	}
	view := makeView(g)
	switch format {
	case "graphml":
		return writeGraphML(w, view, snap.ID)
	case "dot":
		return writeDOT(w, view, snap.ID)
	default:
		return writeMermaid(w, view, snap.ID)
	}
}

type vertex struct {
	key       string
	node      domain.Node
	auxiliary bool
}

type link struct {
	key, source, target string
	edge                domain.Edge
}

type view struct {
	nodes []vertex
	edges []link
}

func makeView(g domain.Graph) view {
	v := view{}
	keys := map[string]string{}
	for _, n := range g.Nodes {
		key := fmt.Sprintf("n%d", len(v.nodes))
		keys[n.ID] = key
		v.nodes = append(v.nodes, vertex{key: key, node: n})
	}
	for i, e := range g.Edges {
		target := keys[e.Target]
		if e.Target == "" {
			target = fmt.Sprintf("u%d", i)
			v.nodes = append(v.nodes, vertex{key: target, auxiliary: true, node: domain.Node{Name: "Sin resolver: " + e.Reference, Kind: "UnresolvedReference"}})
		}
		v.edges = append(v.edges, link{key: fmt.Sprintf("e%d", i), source: keys[e.Source], target: target, edge: e})
	}
	return v
}

func jsonText(v any) string { b, _ := json.Marshal(v); return string(b) }

type xmlKey struct {
	ID   string `xml:"id,attr"`
	For  string `xml:"for,attr"`
	Name string `xml:"attr.name,attr"`
	Type string `xml:"attr.type,attr"`
}
type xmlData struct {
	Key   string `xml:"key,attr"`
	Value string `xml:",chardata"`
}
type xmlNode struct {
	ID   string    `xml:"id,attr"`
	Data []xmlData `xml:"data"`
}
type xmlEdge struct {
	ID     string    `xml:"id,attr"`
	Source string    `xml:"source,attr"`
	Target string    `xml:"target,attr"`
	Data   []xmlData `xml:"data"`
}
type xmlGraph struct {
	ID       string    `xml:"id,attr"`
	Directed string    `xml:"edgedefault,attr"`
	Data     []xmlData `xml:"data"`
	Nodes    []xmlNode `xml:"node"`
	Edges    []xmlEdge `xml:"edge"`
}
type xmlDocument struct {
	XMLName xml.Name `xml:"http://graphml.graphdrawing.org/xmlns graphml"`
	Keys    []xmlKey `xml:"key"`
	Graph   xmlGraph `xml:"graph"`
}

func writeGraphML(w io.Writer, v view, id string) error {
	keys := []xmlKey{}
	for _, k := range []struct{ id, scope, name string }{
		{"snapshot", "graph", "snapshotId"}, {"scope", "graph", "scope"}, {"node", "node", "node"},
		{"edge", "edge", "edge"}, {"kind", "all", "kind"}, {"resolution", "edge", "resolution"},
		{"confidence", "edge", "confidence"}, {"evidence", "edge", "evidence"}, {"auxiliary", "node", "auxiliary"},
	} {
		keys = append(keys, xmlKey{k.id, k.scope, k.name, "string"})
	}
	doc := xmlDocument{Keys: keys, Graph: xmlGraph{ID: "G", Directed: "directed", Data: []xmlData{{"snapshot", id}, {"scope", "full"}}}}
	for _, n := range v.nodes {
		doc.Graph.Nodes = append(doc.Graph.Nodes, xmlNode{n.key, []xmlData{
			{"node", jsonText(n.node)}, {"kind", n.node.Kind}, {"auxiliary", fmt.Sprint(n.auxiliary)},
		}})
	}
	for _, e := range v.edges {
		doc.Graph.Edges = append(doc.Graph.Edges, xmlEdge{e.key, e.source, e.target, []xmlData{
			{"edge", jsonText(e.edge)}, {"kind", e.edge.Kind}, {"resolution", e.edge.Resolution},
			{"confidence", e.edge.Confidence}, {"evidence", jsonText(e.edge.Evidence)},
		}})
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	return enc.Flush()
}

// DOT strings accept escaped quotes, backslashes and line breaks.
func dotString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if unicode.IsControl(r) {
				b.WriteRune(' ')
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func writeDOT(w io.Writer, v view, id string) error {
	b := bufio.NewWriter(w)
	fmt.Fprintf(b, "digraph CodeAtlas {\n  graph [label=%s];\n", dotString("Snapshot "+id+" · full"))
	for _, n := range v.nodes {
		fmt.Fprintf(b, "  %s [label=%s, tooltip=%s];\n", n.key, dotString(n.node.Name), dotString(n.node.Kind+" "+n.node.ID))
	}
	for _, e := range v.edges {
		fmt.Fprintf(b, "  %s -> %s [label=%s, tooltip=%s];\n", e.source, e.target,
			dotString(e.edge.Kind+" "+e.edge.Resolution+" "+e.edge.Confidence), dotString(jsonText(e.edge.Evidence)))
	}
	fmt.Fprintln(b, "}")
	return b.Flush()
}

// Mermaid's decimal entity notation prevents labels from introducing syntax.
func mermaidLabel(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == ' ' {
			b.WriteRune(r)
		} else {
			fmt.Fprintf(&b, "#%d;", r)
		}
	}
	return b.String()
}

func writeMermaid(w io.Writer, v view, id string) error {
	b := bufio.NewWriter(w)
	fmt.Fprintln(b, "flowchart TD")
	fmt.Fprintf(b, "  %%%% snapshot %s scope full\n", id)
	for _, n := range v.nodes {
		fmt.Fprintf(b, "  %s[\"%s\"]\n", n.key, mermaidLabel(n.node.Name))
	}
	for _, e := range v.edges {
		fmt.Fprintf(b, "  %%%% %s id %s evidence %s\n", e.key, mermaidLabel(e.edge.ID), jsonText(e.edge.Evidence))
		fmt.Fprintf(b, "  %s -->|\"%s\"| %s\n", e.source, mermaidLabel(e.edge.Kind+" "+e.edge.Resolution+" "+e.edge.Confidence), e.target)
	}
	return b.Flush()
}
