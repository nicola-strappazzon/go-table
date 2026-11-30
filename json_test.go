package table

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestToJSON(t *testing.T) {
	tbl := New().Title("Example").FitWidth(20)
	tbl.Add("second-long-name", int64(9007199254740993), true, nil)
	tbl.Add("first-long-name", int64(1024), false, "line\nbreak")
	tbl.Add("excluded", int64(0), false, "")
	tbl.Column(0, Column{Name: "NAME", MaxWidth: 3, Truncate: 2})
	tbl.Column(1, Column{Name: "BYTES", Format: Bytes})
	tbl.Column(2, Column{Name: "ACTIVE"})
	tbl.Column(3, Column{Name: "NOTE"})
	tbl.FilterBy(1, "> 0").SortBy(1).Total(1)
	data, err := tbl.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	want := `{"title":"Example","rows":[{"ACTIVE":false,"BYTES":1024,"NAME":"first-long-name","NOTE":"line\nbreak"},{"ACTIVE":true,"BYTES":9007199254740993,"NAME":"second-long-name","NOTE":null}]}`
	if string(data) != want {
		t.Errorf("got %s, want %s", data, want)
	}
	if tbl.Count() != 3 || tbl.Rows()[0].Fields[0].Value != "second-long-name" {
		t.Error("ToJSON modified the source table")
	}
	if strings.Contains(string(data), DOWN_ARROW) {
		t.Error("sort decoration leaked into JSON")
	}
}

func TestRowToJSON(t *testing.T) {
	r := NewRow().Title("Health").Add(Field{Name: "uptime", Value: 60, Format: Duration}).Add(Field{Name: "status", Value: "green"})
	data, err := r.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"title":"Health","rows":[{"status":"green","uptime":60}]}` {
		t.Errorf("unexpected JSON: %s", data)
	}
}

func TestJSONEmptyAndUnnamed(t *testing.T) {
	data, err := New().ToJSON()
	if err != nil || string(data) != `{"title":"","rows":[]}` {
		t.Fatalf("empty: %s, %v", data, err)
	}
	data, err = New().Add(1, "two").ToJSON()
	if err != nil || !json.Valid(data) || !strings.Contains(string(data), `"0":1`) || !strings.Contains(string(data), `"1":"two"`) {
		t.Fatalf("unnamed: %s, %v", data, err)
	}
}

func TestJSONErrors(t *testing.T) {
	tbl := New().Add(1, 2).Column(0, Column{Name: "same"}).Column(1, Column{Name: "same"})
	if _, err := tbl.ToJSON(); err == nil {
		t.Error("duplicate columns silently lost data")
	}
	r := NewRow().Add(Field{Name: "same", Value: 1}).Add(Field{Name: "same", Value: 2})
	if _, err := r.ToJSON(); err == nil {
		t.Error("duplicate fields silently lost data")
	}
	if _, err := New().Add(math.NaN()).ToJSON(); err == nil {
		t.Error("unsupported values must return an error")
	}
}
