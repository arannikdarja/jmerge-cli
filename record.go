package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// updatedField is the optional timestamp consulted when two rows share a key.
const updatedField = "updated_at"

// Record is one JSONL row plus the provenance needed to resolve conflicts.
type Record struct {
	Key     string
	Fields  map[string]any
	Updated time.Time
	HasTime bool
	Source  string
	Line    int
}

// ErrMissingKey reports a row that does not carry the configured key path.
var ErrMissingKey = errors.New("missing key field")

// ParseRecord decodes a single JSONL line and extracts its merge key.
func ParseRecord(line []byte, keyPath string) (Record, error) {
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	var fields map[string]any
	if err := dec.Decode(&fields); err != nil {
		return Record{}, err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return Record{}, errors.New("trailing data after JSON object")
	}
	key, ok := LookupString(fields, keyPath)
	if !ok {
		return Record{}, fmt.Errorf("%w %q", ErrMissingKey, keyPath)
	}
	rec := Record{Key: key, Fields: fields}
	if raw, ok := LookupString(fields, updatedField); ok {
		if ts, err := time.Parse(time.RFC3339, raw); err == nil {
			rec.Updated = ts
			rec.HasTime = true
		}
	}
	return rec, nil
}

// LookupString resolves a dotted path against nested objects and renders the
// leaf as a string. Strings, numbers, and booleans are accepted.
func LookupString(fields map[string]any, path string) (string, bool) {
	var node any = fields
	for _, part := range strings.Split(path, ".") {
		obj, ok := node.(map[string]any)
		if !ok {
			return "", false
		}
		node, ok = obj[part]
		if !ok {
			return "", false
		}
	}
	switch v := node.(type) {
	case string:
		return v, v != ""
	case json.Number:
		return v.String(), true
	case bool:
		return strconv.FormatBool(v), true
	}
	return "", false
}
