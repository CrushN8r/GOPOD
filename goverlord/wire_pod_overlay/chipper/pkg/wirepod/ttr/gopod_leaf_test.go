package wirepod_ttr

import "testing"

// TestLeaf: a given value point is the leaf - its own words always given, its notes after it as
// details the reply may add (value_points.leaf); a point without notes is given as written.
func TestLeaf(t *testing.T) {
	saved := gopodBrobotsSettings.ValuePoints
	defer func() { gopodBrobotsSettings.ValuePoints = saved }()
	gopodBrobotsSettings.ValuePoints.Notes = map[string]string{"bbq 1": "BBQs | burger trucks | hot-dog cars"}
	gopodBrobotsSettings.ValuePoints.Leaf = "{point} - details you may add, or leave out: {notes}"
	if got, want := gopodLeaf("1. GOPOD can do BBQs too!", "bbq", 1), "1. GOPOD can do BBQs too! - details you may add, or leave out: burger trucks; hot-dog cars"; got != want {
		t.Fatalf("leaf with notes:\n got %q\nwant %q", got, want)
	}
	if got := gopodLeaf("2. LEGO crew.", "bbq", 2); got != "2. LEGO crew." {
		t.Fatalf("a point without notes is given as written, got %q", got)
	}
	gopodBrobotsSettings.ValuePoints.Leaf = ""
	if got := gopodLeaf("1. GOPOD can do BBQs too!", "bbq", 1); got != "1. GOPOD can do BBQs too!" {
		t.Fatalf("no leaf setting: the point as written, got %q", got)
	}
	if gopodBrobotsSettings.ValuePoints.Leaf = saved.Leaf; saved.Leaf == "" {
		t.Fatal("value_points.leaf is missing from the game settings")
	}
}
