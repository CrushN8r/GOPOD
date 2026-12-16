package wirepod_ttr

import (
	"strings"
	"testing"
)

// TestTopicClusterFormatAsks: test part 1's asks - every card's own first ask finds its card and
// carries its headline in the flat line (system-test-topic-cluster-format). The card format count
// is held by TestCardFormat's allowance.
func TestTopicClusterFormatAsks(t *testing.T) {
	r := gopodFlatCheck(false)
	if r.Total < 50 {
		t.Fatalf("only %d asks checked", r.Total)
	}
	if r.Pass != r.Total {
		var bad []string
		for _, row := range r.Rows {
			if strings.HasPrefix(row, "FAIL") {
				bad = append(bad, strings.SplitN(row, "\n", 2)[0])
			}
		}
		t.Errorf("%d of %d asks pass:\n%s", r.Pass, r.Total, strings.Join(bad, "\n"))
	}
}
