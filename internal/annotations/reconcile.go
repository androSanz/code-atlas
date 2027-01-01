package annotations

import (
	"fmt"
	"sort"

	"codeatlas/internal/domain"
)

type Reconciliation struct {
	Sidecar        Sidecar  `json:"sidecar"`
	MissingNodes   []string `json:"missingNodes"`
	ReviewRequired bool     `json:"reviewRequired"`
}

// Reconcile proposes a new revision using only unchanged node identities.
// Missing references are reported for human review. The input is untouched.
func Reconcile(s Sidecar, root, fingerprint string, graph domain.Graph) (Reconciliation, error) {
	if s.Version != Version || s.RootID != root || root == "" || fingerprint == "" || s.Revision < 1 || s.GraphFingerprint == "" {
		return Reconciliation{}, fmt.Errorf("incompatible sidecar root or version")
	}
	result := Reconciliation{Sidecar: s, MissingNodes: []string{}, ReviewRequired: s.GraphFingerprint != fingerprint}
	result.Sidecar.GraphFingerprint = fingerprint
	result.Sidecar.Revision++
	result.Sidecar.Groups = make([]Group, 0, len(s.Groups))
	known := map[string]bool{}
	for _, n := range graph.Nodes {
		known[n.ID] = true
	}
	missing := map[string]bool{}
	for _, g := range s.Groups {
		copy := g
		copy.Parents = append([]string{}, g.Parents...)
		copy.NodeIDs = []string{}
		for _, id := range g.NodeIDs {
			if known[id] {
				copy.NodeIDs = append(copy.NodeIDs, id)
			} else {
				missing[id] = true
			}
		}
		if result.ReviewRequired && copy.Review == "accepted" {
			copy.Review = "proposed"
		}
		result.Sidecar.Groups = append(result.Sidecar.Groups, copy)
	}
	if len(missing) > 0 {
		result.ReviewRequired = true
		for i := range result.Sidecar.Groups {
			if result.Sidecar.Groups[i].Review == "accepted" {
				result.Sidecar.Groups[i].Review = "proposed"
			}
		}
	}
	for id := range missing {
		result.MissingNodes = append(result.MissingNodes, id)
	}
	sort.Strings(result.MissingNodes)
	if err := result.Sidecar.Validate(root, fingerprint, graph); err != nil {
		return Reconciliation{}, err
	}
	return result, nil
}
