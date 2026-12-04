package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Stats summarises a merge run.
type Stats struct {
	Lines int
	Keys  int
}

// MergeFiles reads every path in argument order and keeps the newest row per
// key. The returned records are sorted by key.
func MergeFiles(paths []string, keyPath string) ([]Record, Stats, error) {
	var stats Stats
	byKey := make(map[string]Record)
	for _, path := range paths {
		if err := mergeFile(path, keyPath, byKey, &stats); err != nil {
			return nil, stats, err
		}
	}
	records := make([]Record, 0, len(byKey))
	for _, rec := range byKey {
		records = append(records, rec)
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Key < records[j].Key })
	stats.Keys = len(records)
	return records, stats, nil
}

func mergeFile(path, keyPath string, byKey map[string]Record, stats *Stats) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			continue
		}
		rec, err := ParseRecord([]byte(raw), keyPath)
		if err != nil {
			return fmt.Errorf("%s:%d: %w", path, line, err)
		}
		rec.Source = path
		rec.Line = line
		stats.Lines++
		if prev, ok := byKey[rec.Key]; ok && !newer(rec, prev) {
			continue
		}
		byKey[rec.Key] = rec
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// newer reports whether candidate should replace current. Timestamped rows
// beat untimestamped ones; when both carry a timestamp the later instant wins,
// and full ties fall back to input order.
func newer(candidate, current Record) bool {
	switch {
	case candidate.HasTime && current.HasTime:
		return !candidate.Updated.Before(current.Updated)
	case candidate.HasTime:
		return true
	case current.HasTime:
		return false
	default:
		return true
	}
}

// WriteRecords emits one compact JSON object per line.
func WriteRecords(w io.Writer, records []Record) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, rec := range records {
		if err := enc.Encode(rec.Fields); err != nil {
			return err
		}
	}
	return nil
}
