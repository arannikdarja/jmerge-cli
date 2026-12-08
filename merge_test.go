package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestLookupString(t *testing.T) {
	fields := map[string]any{
		"id":   "a1",
		"n":    json.Number("42"),
		"ok":   true,
		"meta": map[string]any{"schema": "user.v2"},
	}
	cases := []struct {
		name string
		path string
		want string
		ok   bool
	}{
		{"top level", "id", "a1", true},
		{"nested", "meta.schema", "user.v2", true},
		{"number", "n", "42", true},
		{"bool", "ok", "true", true},
		{"missing leaf", "meta.absent", "", false},
		{"through scalar", "id.inner", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := LookupString(fields, tc.path)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("LookupString(%q) = %q, %v; want %q, %v", tc.path, got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestParseRecord(t *testing.T) {
	cases := []struct {
		name    string
		line    string
		keyPath string
		wantKey string
		hasTime bool
		wantErr error
	}{
		{"timestamped", `{"id":"x","updated_at":"2024-05-01T10:00:00Z"}`, "id", "x", true, nil},
		{"plain", `{"id":"y"}`, "id", "y", false, nil},
		{"bad timestamp ignored", `{"id":"z","updated_at":"yesterday"}`, "id", "z", false, nil},
		{"nested key", `{"meta":{"schema":"user.v2"}}`, "meta.schema", "user.v2", false, nil},
		{"missing key", `{"name":"q"}`, "id", "", false, ErrMissingKey},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec, err := ParseRecord([]byte(tc.line), tc.keyPath)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v; want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if rec.Key != tc.wantKey || rec.HasTime != tc.hasTime {
				t.Fatalf("record = %+v; want key %q hasTime %v", rec, tc.wantKey, tc.hasTime)
			}
		})
	}
}

func TestMergeFiles(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a.jsonl")
	second := filepath.Join(dir, "b.jsonl")
	writeFile(t, first, `{"id":"k1","v":1,"updated_at":"2024-01-01T00:00:00Z"}
{"id":"k2","v":1}
`)
	writeFile(t, second, `{"id":"k1","v":2,"updated_at":"2024-03-01T00:00:00Z"}
{"id":"k2","v":2}
{"id":"k3","v":9}
`)
	records, stats, err := MergeFiles([]string{first, second}, "id")
	if err != nil {
		t.Fatalf("MergeFiles: %v", err)
	}
	if stats.Lines != 5 || stats.Keys != 3 {
		t.Fatalf("stats = %+v; want 5 lines and 3 keys", stats)
	}
	gotKeys := make([]string, len(records))
	for i, rec := range records {
		gotKeys[i] = rec.Key
	}
	if strings.Join(gotKeys, ",") != "k1,k2,k3" {
		t.Fatalf("keys = %v", gotKeys)
	}
	want := map[string]string{"k1": "2", "k2": "2", "k3": "9"}
	for _, rec := range records {
		num, ok := rec.Fields["v"].(json.Number)
		if !ok {
			t.Fatalf("key %s: v is %T", rec.Key, rec.Fields["v"])
		}
		if num.String() != want[rec.Key] {
			t.Fatalf("key %s: v = %s; want %s", rec.Key, num.String(), want[rec.Key])
		}
	}
}

func TestRunWritesSortedLines(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.jsonl")
	writeFile(t, in, "{\"id\":\"b\"}\n{\"id\":\"a\"}\n")
	var out, errBuf bytes.Buffer
	if code := run([]string{in}, &out, &errBuf); code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, errBuf.String())
	}
	got := strings.TrimSpace(out.String())
	if got != "{\"id\":\"a\"}\n{\"id\":\"b\"}" {
		t.Fatalf("stdout = %q", got)
	}
}

func TestRunNeedsInput(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("exit = %d; want 2", code)
	}
}
