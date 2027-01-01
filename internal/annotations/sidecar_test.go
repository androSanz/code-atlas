package annotations

import (
	"codeatlas/internal/domain"
	"testing"
)

func TestValidation(t *testing.T) {
	g := domain.Graph{Nodes: []domain.Node{{ID: "n"}}}
	s := Sidecar{Version: Version, RootID: "r", GraphFingerprint: "f", Revision: 1, Groups: []Group{{ID: "a", Name: "A", NodeIDs: []string{"n"}, Origin: "manual", Review: "accepted", Reason: "review"}}}
	if err := s.Validate("r", "f", g); err != nil {
		t.Fatal(err)
	}
	s.Groups[0].Parents = []string{"a"}
	if s.Validate("r", "f", g) == nil {
		t.Fatal("cycle accepted")
	}
	s.Groups[0].Parents = nil
	if s.Validate("r", "changed", g) == nil {
		t.Fatal("stale accepted")
	}
}
