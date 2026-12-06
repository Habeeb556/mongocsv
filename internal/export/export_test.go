package export

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func row(t *testing.T, raw string) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var doc map[string]any
	if err := decoder.Decode(&doc); err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	return doc
}

func TestRowFlattensAndUnwraps(t *testing.T) {
	doc := row(t, `{
		"_id": {"$oid": "65f0a1b2c3d4e5f60718293a"},
		"customer": {"name": "ACME", "city": "Cairo"},
		"tags": ["paid", "priority"],
		"total": {"$numberDecimal": "12.50"},
		"when": {"$date": "2026-01-02T03:04:05.000Z"},
		"paid": true,
		"note": null
	}`)

	flat := Row(doc)
	want := map[string]string{
		"_id":           "65f0a1b2c3d4e5f60718293a",
		"customer.name": "ACME",
		"customer.city": "Cairo",
		"tags":          `["paid","priority"]`,
		"total":         "12.50",
		"when":          "2026-01-02T03:04:05.000Z",
		"paid":          "true",
		"note":          "",
	}
	for key, value := range want {
		if flat[key] != value {
			t.Errorf("%s = %q, want %q", key, flat[key], value)
		}
	}
}

func TestDateFromMilliseconds(t *testing.T) {
	doc := row(t, `{"when": {"$date": {"$numberLong": "1767327845000"}}}`)
	if got := Row(doc)["when"]; got != "2026-01-02T04:24:05.000Z" {
		t.Errorf("when = %q", got)
	}
}

func TestColumnsFollowTheScriptThenTheRest(t *testing.T) {
	rows := []map[string]any{
		row(t, `{"_id":{"$oid":"aa"},"customer":{"name":"ACME","city":"Cairo"},"tags":["a"]}`),
		row(t, `{"_id":{"$oid":"bb"},"customer":{"name":"Beta"},"extra":1}`),
	}
	columns := Columns(rows, []string{"_id", "customer", "tags"})
	got := strings.Join(columns, ",")
	want := "_id,customer.city,customer.name,tags,extra"
	if got != want {
		t.Errorf("columns = %s, want %s", got, want)
	}
}

func TestWriteQuotesAndBOM(t *testing.T) {
	rows := []map[string]any{
		row(t, `{"name":"ACME, Inc","note":"said \"hi\"","total":12.5}`),
		row(t, `{"name":"Beta"}`),
	}
	columns := Columns(rows, []string{"name", "note", "total"})

	var plain bytes.Buffer
	if err := Write(&plain, columns, rows, false); err != nil {
		t.Fatal(err)
	}
	got := plain.String()
	want := "name,note,total\n\"ACME, Inc\",\"said \"\"hi\"\"\",12.5\nBeta,,\n"
	if got != want {
		t.Errorf("csv = %q, want %q", got, want)
	}

	var excel bytes.Buffer
	if err := Write(&excel, columns, rows, true); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(excel.String(), "\ufeff") {
		t.Error("the Excel BOM is missing")
	}
}

func TestRecordsLimit(t *testing.T) {
	rows := []map[string]any{row(t, `{"a":1}`), row(t, `{"a":2}`), row(t, `{"a":3}`)}
	got := Records(rows, []string{"a"}, 2)
	if len(got) != 2 {
		t.Fatalf("records = %d, want 2", len(got))
	}
	if got[1][0] != "2" {
		t.Errorf("second record = %v", got[1])
	}
}
