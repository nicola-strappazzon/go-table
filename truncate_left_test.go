package table

import (
	"strings"
	"testing"
)

func TestFitWidthTruncatesFromLeft(t *testing.T) {
	for _, width := range []int{24, 80} {
		tbl := New().(*table)
		name := "production-elasticsearch-node-07"
		tbl.Add("id", name, 42)
		tbl.Column(0, Column{Name: "ID"})
		tbl.Column(1, Column{Name: "NAME", MaxWidth: width, TruncateLeft: true})
		tbl.Column(2, Column{Name: "CPU"})
		tbl.Margin(Margin{Left: 2}).Padding(2).FitWidth(width)
		tbl.calculateColumnStats()
		tbl.fitColumns()
		got := tbl.buildRow(0, tbl.rows[0])
		if width == 24 {
			if !strings.Contains(got, "...-node-07") || tbl.naturalWidth() != width {
				t.Fatalf("row %q, width %d", got, tbl.naturalWidth())
			}
		} else if !strings.Contains(got, name) {
			t.Fatalf("name truncated despite available space: %q", got)
		}
		if !strings.HasSuffix(got, "42") {
			t.Fatalf("numeric value changed: %q", got)
		}
		if tbl.rows[0].Fields[1].Value != name {
			t.Fatal("original name was modified")
		}
	}
}

func TestTruncateLeftUnicode(t *testing.T) {
	got := truncateRendered("prefix-节点-07", 8, Column{MaxWidth: 8, TruncateLeft: true})
	if got != "...节点-07" {
		t.Fatalf("got %q", got)
	}
}
