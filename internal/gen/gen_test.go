package gen_test

import (
	"reflect"
	"testing"

	"github.com/anya99katran/fixgen-cli/internal/gen"
	"github.com/anya99katran/fixgen-cli/internal/schema"
)

const sample = `{
  "name": "order",
  "fields": [
    {"name": "id", "type": "uuid"},
    {"name": "status", "type": "enum", "values": ["new", "paid", "shipped"]},
    {"name": "total", "type": "int", "min": 10, "max": 20},
    {"name": "ratio", "type": "float", "min": 0, "max": 1}
  ]
}`

func loadSchema(t *testing.T) *schema.Schema {
	t.Helper()
	s, err := schema.Parse([]byte(sample))
	if err != nil {
		t.Fatalf("parse sample schema: %v", err)
	}
	return s
}

func TestSameSeedSameRecords(t *testing.T) {
	s := loadSchema(t)
	first, err := gen.New(9).Records(s, 5)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	second, err := gen.New(9).Records(s, 5)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("same seed produced different records")
	}
}

func TestDifferentSeedDiffers(t *testing.T) {
	s := loadSchema(t)
	first, err := gen.New(9).Records(s, 5)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	second, err := gen.New(10).Records(s, 5)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if reflect.DeepEqual(first, second) {
		t.Fatal("different seeds produced identical records")
	}
}

func TestCountZeroReturnsEmptySlice(t *testing.T) {
	s := loadSchema(t)
	records, err := gen.New(1).Records(s, 0)
	if err != nil {
		t.Fatalf("zero count: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("expected no records, got %d", len(records))
	}
}

func TestIntBoundsRespected(t *testing.T) {
	s := loadSchema(t)
	records, err := gen.New(4).Records(s, 50)
	if err != nil {
		t.Fatalf("records: %v", err)
	}
	for _, rec := range records {
		v, ok := rec["total"].(int64)
		if !ok {
			t.Fatalf("total has type %T, want int64", rec["total"])
		}
		if v < 10 || v > 20 {
			t.Fatalf("total %d outside declared bounds", v)
		}
	}
}

func TestEnumValuesComeFromSchema(t *testing.T) {
	s := loadSchema(t)
	allowed := map[string]bool{"new": true, "paid": true, "shipped": true}
	records, err := gen.New(7).Records(s, 30)
	if err != nil {
		t.Fatalf("records: %v", err)
	}
	for _, rec := range records {
		status, _ := rec["status"].(string)
		if !allowed[status] {
			t.Fatalf("status %q is not declared in the schema", status)
		}
	}
}

func TestParseRejectsUnknownType(t *testing.T) {
	_, err := schema.Parse([]byte(`{"name":"x","fields":[{"name":"a","type":"date"}]}`))
	if err == nil {
		t.Fatal("expected an error for an unknown field type")
	}
}

func TestParseRejectsDuplicateField(t *testing.T) {
	_, err := schema.Parse([]byte(`{"name":"x","fields":[{"name":"a","type":"bool"},{"name":"a","type":"int"}]}`))
	if err == nil {
		t.Fatal("expected an error for a duplicated field name")
	}
}
