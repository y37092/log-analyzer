package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/y37092/log-analyzer/internal/stats"
)

// failingWriter 模拟写入失败。
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func newTestStatistics() *stats.Statistics {
	s := stats.New()
	s.Add(200, "/a&b", 0.25)
	s.Add(200, "/a&b", 0.75)
	s.Add(404, "/c", 0.5)
	s.AddSkipped()

	return s
}

func TestWriteText(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteText(&buf, newTestStatistics(), 1); err != nil {
		t.Fatalf("WriteText() error = %v", err)
	}

	for _, want := range []string{
		"总行数：4\n",
		"坏行数：1\n",
		"平均耗时：0.500 秒\n",
		"P95 耗时：0.750 秒\n",
	} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("output = %q, want it to contain %q", buf.String(), want)
		}
	}
}

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, newTestStatistics(), 1); err != nil {
		t.Fatalf("WriteJSON() error = %v", err)
	}

	want := `{"total_lines":4,"skipped_lines":1,"mean_seconds":0.5,"p95_seconds":0.75,` +
		`"status_counts":[{"status":200,"count":2},{"status":404,"count":1}],` +
		`"top_paths":[{"path":"/a&b","count":2}]}`

	var got bytes.Buffer
	if err := json.Compact(&got, buf.Bytes()); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if strings.TrimSpace(got.String()) != want {
		t.Errorf("got  %s\nwant %s", got.String(), want)
	}
}

func TestWriteEmpty(t *testing.T) {
	var text, jsonOut bytes.Buffer

	if err := WriteText(&text, stats.New(), 10); err != nil {
		t.Fatalf("WriteText() error = %v", err)
	}

	if strings.Contains(text.String(), "NaN") {
		t.Errorf("text output contains NaN: %q", text.String())
	}

	if err := WriteJSON(&jsonOut, stats.New(), 10); err != nil {
		t.Fatalf("WriteJSON() error = %v", err)
	}

	for _, want := range []string{`"status_counts": []`, `"top_paths": []`} {
		if !strings.Contains(jsonOut.String(), want) {
			t.Errorf("output = %q, want it to contain %q", jsonOut.String(), want)
		}
	}
}

func TestWriteReturnsError(t *testing.T) {
	writers := map[string]func(io.Writer, *stats.Statistics, int) error{
		"text": WriteText,
		"json": WriteJSON,
	}

	for name, write := range writers {
		t.Run(name, func(t *testing.T) {
			if err := write(failingWriter{}, newTestStatistics(), 10); err == nil {
				t.Error("expected write error, got nil")
			}

			if err := write(io.Discard, nil, 10); err == nil {
				t.Error("expected error for nil result, got nil")
			}
		})
	}
}
