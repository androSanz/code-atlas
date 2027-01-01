// Package annotations validates portable human reviews separately from snapshots.
package annotations

import (
	"fmt"

	"codeatlas/internal/domain"
)

const Version = "annotations-v1"

type Group struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Parents []string `json:"parents"`
	NodeIDs []string `json:"nodeIds"`
	Origin  string   `json:"origin"`
	Review  string   `json:"review"`
	Reason  string   `json:"reason"`
}
type Sidecar struct {
	Version          string  `json:"schemaVersion"`
	RootID           string  `json:"rootId"`
	GraphFingerprint string  `json:"graphFingerprint"`
	Revision         int     `json:"revision"`
	Groups           []Group `json:"groups"`
}

// Validate rejects stale references and cyclic group hierarchies.
func (s Sidecar) Validate(root, fingerprint string, g domain.Graph) error {
	if s.Version != Version || s.RootID != root || s.GraphFingerprint != fingerprint || root == "" || fingerprint == "" || s.Revision < 1 {
		return fmt.Errorf("incompatible sidecar identity or version")
	}
	if len(s.Groups) > 512 {
		return fmt.Errorf("too many groups")
	}
	nodes := map[string]bool{}
	for _, n := range g.Nodes {
		nodes[n.ID] = true
	}
	groups := map[string]Group{}
	memberships, occurrences := 0, map[string]int{}
	for _, v := range s.Groups {
		if len(v.Parents) > 16 {
			return fmt.Errorf("too many parents")
		}
		parents := map[string]bool{}
		for _, parent := range v.Parents {
			if parent == "" || parents[parent] {
				return fmt.Errorf("invalid or duplicate parent")
			}
			parents[parent] = true
		}
		memberships += len(v.NodeIDs)
		if memberships > 16384 {
			return fmt.Errorf("too many memberships")
		}
		if v.ID == "" || v.Name == "" || v.Reason == "" || groups[v.ID].ID != "" {
			return fmt.Errorf("invalid group")
		}
		if v.Origin != "manual" && v.Origin != "inferred" && v.Origin != "detected" {
			return fmt.Errorf("invalid origin")
		}
		if v.Review != "proposed" && v.Review != "accepted" && v.Review != "rejected" {
			return fmt.Errorf("invalid review")
		}
		seen := map[string]bool{}
		for _, id := range v.NodeIDs {
			if !nodes[id] || seen[id] {
				return fmt.Errorf("unknown or duplicate node %q", id)
			}
			seen[id] = true
			occurrences[id]++
			if occurrences[id] > 32 {
				return fmt.Errorf("too many groups for node %q", id)
			}
		}
		groups[v.ID] = v
	}
	state := map[string]int{}
	var visit func(string) error
	visit = func(id string) error {
		if state[id] == 1 {
			return fmt.Errorf("group hierarchy cycle")
		}
		if state[id] == 2 {
			return nil
		}
		group, ok := groups[id]
		if !ok {
			return fmt.Errorf("unknown parent %q", id)
		}
		state[id] = 1
		for _, p := range group.Parents {
			if err := visit(p); err != nil {
				return err
			}
		}
		state[id] = 2
		return nil
	}
	for id := range groups {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}
