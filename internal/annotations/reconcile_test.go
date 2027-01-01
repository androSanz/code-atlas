package annotations

import (
	"codeatlas/internal/domain"
	"testing"
)

func TestReconciliationRequiresReview(t *testing.T) {
	s := Sidecar{Version: Version, RootID: "root", GraphFingerprint: "old", Revision: 2, Groups: []Group{{ID: "g", Name: "G", NodeIDs: []string{"keep", "gone"}, Origin: "manual", Review: "accepted", Reason: "test"}}}
	g := domain.Graph{Nodes: []domain.Node{{ID: "keep"}}}
	r, err := Reconcile(s, "root", "new", g)
	if err != nil || !r.ReviewRequired || len(r.MissingNodes) != 1 || r.MissingNodes[0] != "gone" || r.Sidecar.Groups[0].Review != "proposed" || r.Sidecar.Revision != 3 {
		t.Fatal(r, err)
	}
	if s.Groups[0].Review != "accepted" || len(s.Groups[0].NodeIDs) != 2 {
		t.Fatal("input mutated")
	}
	if _, err = Reconcile(s, "other", "new", g); err == nil {
		t.Fatal("cross-root reconciliation")
	}
}
