package table

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ToJSON serializes the selected rows with their original values. Formatting,
// truncation, colours and footer totals are presentation-only and are omitted.
// Explicit filters and sorting apply without modifying the table.
func (t *table) ToJSON() ([]byte, error) {
	rows := make(Rows, 0, len(t.rows))
	for _, row := range t.rows {
		include := true
		for index, condition := range t.filters {
			if !row.Fields[index].EvalCondition(condition) {
				include = false
				break
			}
		}
		if include {
			rows = append(rows, row)
		}
	}
	if t.sortSet {
		rows.SortBy(t.sortColumn)
	}
	values := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		fields := make(map[string]any, len(row.Fields))
		for i, field := range row.Fields {
			name := strings.TrimSuffix(t.columns[i].Name, DOWN_ARROW)
			if name == "" {
				name = strconv.Itoa(i)
			}
			if _, exists := fields[name]; exists {
				return nil, fmt.Errorf("duplicate JSON column %q", name)
			}
			fields[name] = field.Value
		}
		values = append(values, fields)
	}
	return marshalJSON(t.title, values)
}

// ToJSON serializes a vertical row using the same document shape as a table.
func (r *Row) ToJSON() ([]byte, error) {
	fields := make(map[string]any, len(r.Fields))
	for i, field := range r.Fields {
		name := field.Name
		if name == "" {
			name = strconv.Itoa(i)
		}
		if _, exists := fields[name]; exists {
			return nil, fmt.Errorf("duplicate JSON field %q", name)
		}
		fields[name] = field.Value
	}
	return marshalJSON(r.title, []map[string]any{fields})
}

func marshalJSON(title string, rows []map[string]any) ([]byte, error) {
	return json.Marshal(struct {
		Title string           `json:"title"`
		Rows  []map[string]any `json:"rows"`
	}{title, rows})
}
