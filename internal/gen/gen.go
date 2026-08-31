// Package gen turns a validated schema into deterministic fixture records.
package gen

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/anya99katran/fixgen-cli/internal/schema"
)

var (
	adjectives = []string{"amber", "brisk", "calm", "dusty", "eager", "fuzzy", "glossy"}
	nouns      = []string{"anchor", "beacon", "cobalt", "delta", "ember", "fiber", "grove"}
)

// Generator produces deterministic fixture records from a schema.
type Generator struct {
	rng *rand.Rand
	now time.Time
}

// New returns a generator seeded with seed.
func New(seed int64) *Generator {
	return &Generator{rng: rand.New(rand.NewSource(seed)), now: time.Unix(1700000000, 0).UTC()}
}

// Record builds a single fixture record.
func (g *Generator) Record(s *schema.Schema) (map[string]any, error) {
	rec := make(map[string]any, len(s.Fields))
	for _, f := range s.Fields {
		v, err := g.value(f)
		if err != nil {
			return nil, err
		}
		rec[f.Name] = v
	}
	return rec, nil
}

// Records builds count fixture records in schema field order.
func (g *Generator) Records(s *schema.Schema, count int) ([]map[string]any, error) {
	if count < 0 {
		return nil, fmt.Errorf("count must be zero or more, got %d", count)
	}
	out := make([]map[string]any, 0, count)
	for i := 0; i < count; i++ {
		rec, err := g.Record(s)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

func (g *Generator) value(f schema.Field) (any, error) {
	if f.Nullable && g.rng.Intn(10) == 0 {
		return nil, nil
	}
	switch f.Type {
	case schema.TypeString:
		word := adjectives[g.rng.Intn(len(adjectives))] + "-" + nouns[g.rng.Intn(len(nouns))]
		return f.Prefix + word, nil
	case schema.TypeInt:
		lo, hi := intBounds(f, 0, 1000)
		return lo + g.rng.Int63n(hi-lo+1), nil
	case schema.TypeFloat:
		lo, hi := floatBounds(f, 0, 1)
		return lo + g.rng.Float64()*(hi-lo), nil
	case schema.TypeBool:
		return g.rng.Intn(2) == 1, nil
	case schema.TypeEnum:
		return f.Values[g.rng.Intn(len(f.Values))], nil
	case schema.TypeUUID:
		return g.uuid(), nil
	case schema.TypeTimestamp:
		offset := time.Duration(g.rng.Intn(365*24)) * time.Hour
		return g.now.Add(-offset).Format(time.RFC3339), nil
	}
	return nil, fmt.Errorf("unsupported type %q", f.Type)
}

func intBounds(f schema.Field, defLo, defHi int64) (int64, int64) {
	lo, hi := defLo, defHi
	if f.Min != nil {
		lo = int64(*f.Min)
	}
	if f.Max != nil {
		hi = int64(*f.Max)
	}
	if hi < lo {
		hi = lo
	}
	return lo, hi
}

func floatBounds(f schema.Field, defLo, defHi float64) (float64, float64) {
	lo, hi := defLo, defHi
	if f.Min != nil {
		lo = *f.Min
	}
	if f.Max != nil {
		hi = *f.Max
	}
	if hi < lo {
		hi = lo
	}
	return lo, hi
}

func (g *Generator) uuid() string {
	var b [16]byte
	for i := range b {
		b[i] = byte(g.rng.Intn(256))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Marshal renders records as indented JSON with a trailing newline.
func Marshal(records []map[string]any) ([]byte, error) {
	out, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode records: %w", err)
	}
	return append(out, '\n'), nil
}
