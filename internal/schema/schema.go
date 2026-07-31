// Package schema loads and validates fixture schema documents.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// Type enumerates the field types the generator understands.
type Type string

const (
	TypeString    Type = "string"
	TypeInt       Type = "int"
	TypeFloat     Type = "float"
	TypeBool      Type = "bool"
	TypeEnum      Type = "enum"
	TypeUUID      Type = "uuid"
	TypeTimestamp Type = "timestamp"
)

// Field describes a single column in a fixture record.
type Field struct {
	Name     string   `json:"name"`
	Type     Type     `json:"type"`
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
	Values   []string `json:"values,omitempty"`
	Prefix   string   `json:"prefix,omitempty"`
	Nullable bool     `json:"nullable,omitempty"`
}

// Schema is the top level fixture description loaded from disk.
type Schema struct {
	Name   string  `json:"name"`
	Fields []Field `json:"fields"`
}

// ErrNoFields is returned when a schema declares nothing to generate.
var ErrNoFields = errors.New("schema has no fields")

// Load reads and validates a schema file from disk.
func Load(path string) (*Schema, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read schema: %w", err)
	}
	return Parse(raw)
}

// Parse decodes a schema document and rejects unknown keys.
func Parse(raw []byte) (*Schema, error) {
	var s Schema
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("decode schema: %w", err)
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

// Validate checks field names, duplicates and type specific options.
func (s *Schema) Validate() error {
	if len(s.Fields) == 0 {
		return ErrNoFields
	}
	seen := make(map[string]bool, len(s.Fields))
	for i, f := range s.Fields {
		if f.Name == "" {
			return fmt.Errorf("field %d: name is required", i)
		}
		if seen[f.Name] {
			return fmt.Errorf("field %q: duplicate name", f.Name)
		}
		seen[f.Name] = true
		if err := f.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (f Field) validate() error {
	switch f.Type {
	case TypeString, TypeInt, TypeFloat, TypeBool, TypeUUID, TypeTimestamp:
	case TypeEnum:
		if len(f.Values) == 0 {
			return fmt.Errorf("field %q: enum needs at least one value", f.Name)
		}
	default:
		return fmt.Errorf("field %q: unknown type %q", f.Name, f.Type)
	}
	if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
		return fmt.Errorf("field %q: min is greater than max", f.Name)
	}
	return nil
}
