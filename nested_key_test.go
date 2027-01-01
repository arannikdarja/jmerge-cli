package main

import (
	"path/filepath"
	"testing"
)

func TestMergeFilesNestedKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "schema.jsonl")
	writeFile(t, path, `{"meta":{"schema":"user.v1"},"n":1}
{"meta":{"schema":"user.v1"},"n":2}
`)
	records, stats, err := MergeFiles([]string{path}, "meta.schema")
	if err != nil {
		t.Fatalf("MergeFiles: %v", err)
	}
	if stats.Keys != 1 {
		t.Fatalf("keys = %d; want 1", stats.Keys)
	}
	if records[0].Key != "user.v1" {
		t.Fatalf("key = %q; want user.v1", records[0].Key)
	}
}
