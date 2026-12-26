package herdr

import (
	"encoding/json"
	"os"
	"testing"
)

func TestScreenWidthsMatchSharedTable(t *testing.T) {
	data, err := os.ReadFile("../../../shared/lib/terminal-cell-widths.json")
	if err != nil {
		t.Fatal(err)
	}
	var ranges [][3]int
	if err := json.Unmarshal(data, &ranges); err != nil {
		t.Fatal(err)
	}
	if len(ranges) != len(screenWidths) {
		t.Fatalf("shared ranges=%d, Go ranges=%d", len(ranges), len(screenWidths))
	}
	for i, r := range ranges {
		g := screenWidths[i]
		if r != [3]int{int(g.lo), int(g.hi), g.w} {
			t.Fatalf("range %d differs from the shared Node table", i)
		}
		if r[0] > r[1] || (i > 0 && ranges[i-1][1] >= r[0]) {
			t.Fatalf("unordered or overlapping range %d", i)
		}
	}
}
