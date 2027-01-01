package architecture

import (
	"context"
	"encoding/json"
	"testing"

	"codeatlas/internal/annotations"
)

func TestReviewedProjectionDAGAndEvidence(t *testing.T) {
	ctx := context.Background()
	graph := fixture()
	base, err := Build(ctx, "s", graph, Options{})
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(base)
	review := annotations.Sidecar{Version: annotations.Version, RootID: "root", GraphFingerprint: base.Fingerprint, Revision: 1, Groups: []annotations.Group{
		{ID: "a", Name: "A", Origin: "manual", Review: "accepted", Reason: "review"},
		{ID: "b", Name: "B", Origin: "manual", Review: "accepted", Reason: "review"},
		{ID: "c", Name: "C", Parents: []string{"a", "b"}, NodeIDs: []string{"x", "y"}, Origin: "manual", Review: "accepted", Reason: "review"},
		{ID: "d", Name: "D", NodeIDs: []string{"x"}, Origin: "manual", Review: "proposed", Reason: "review"},
	}}
	p, err := ApplyAnnotations(ctx, base, review, "root", graph)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal(base)
	if string(before) != string(after) {
		t.Fatal("base mutated")
	}
	ids := map[string]string{}
	for _, g := range p.Groups {
		if g.AnnotationID != "" {
			ids[g.AnnotationID] = g.ID
		}
	}
	if len(ids) != 3 || ids["d"] != "" {
		t.Fatal(ids)
	}
	for _, parent := range []string{"a", "b"} {
		v, err := p.Overview(ids[parent])
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, g := range v.Groups {
			if g.ID == ids["c"] {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing child under %s", parent)
		}
	}
	found := false
	for _, d := range p.Dependencies {
		if d.Source == ids["c"] && d.Target == ids["c"] {
			seen := map[string]bool{}
			for _, id := range d.EdgeIDs {
				if seen[id] {
					t.Fatal("duplicate evidence")
				}
				seen[id] = true
			}
			if !seen["xy"] || !seen["yx"] {
				t.Fatal(d.EdgeIDs)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("missing reviewed dependency")
	}
	review.Groups[0].Review = "proposed"
	if _, err = ApplyAnnotations(ctx, base, review, "root", graph); err == nil {
		t.Fatal("unaccepted parent accepted")
	}
}
