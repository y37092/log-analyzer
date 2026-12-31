package analyzer

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testValidLine = `192.168.1.10 - - [28/Dec/2026:09:00:01 +0800] "GET /api/orders?page=2 HTTP/1.1" 200 1832 "-" "Mozilla/5.0" 0.051`

func TestAnalyzeFileContinuesAfterBadLine(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.log")

	badLine := strings.Replace(
		testValidLine,
		"200 1832",
		"abc 1832",
		1,
	)

	content := strings.Join([]string{
		testValidLine,
		badLine,
		testValidLine,
	}, "\n")

	if err := os.WriteFile(
		filePath,
		[]byte(content),
		0644,
	); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	var stderr bytes.Buffer

	result, err := AnalyzeFile(filePath, &stderr)
	if err != nil {
		t.Fatalf("AnalyzeFile() error = %v", err)
	}

	// 第二行应该解析失败。
	if !strings.Contains(stderr.String(), "第 2 行") {
		t.Errorf(
			"stderr = %q, want it to contain 第 2 行",
			stderr.String(),
		)
	}

	// 第一行和第三行应该正常统计。
	statusCounts := result.StatusCounts()

	if len(statusCounts) != 1 {
		t.Fatalf("status count length = %d, want 1", len(statusCounts))
	}

	if statusCounts[0].StatusCode != 200 {
		t.Errorf(
			"StatusCode = %d, want 200",
			statusCounts[0].StatusCode,
		)
	}

	if statusCounts[0].Count != 2 {
		t.Errorf(
			"Count = %d, want 2",
			statusCounts[0].Count,
		)
	}

	paths := result.TopPaths(10)

	if len(paths) != 1 {
		t.Fatalf("path count = %d, want 1", len(paths))
	}

	if paths[0].Path != "/api/orders" {
		t.Errorf(
			"Path = %q, want /api/orders",
			paths[0].Path,
		)
	}

	if paths[0].Count != 2 {
		t.Errorf(
			"Path count = %d, want 2",
			paths[0].Count,
		)
	}
}

func TestAnalyzeFileRejectsLongLine(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "long.log")

	// 构造超过 1 MB 的一行。
	content := strings.Repeat("a", 2*maxLogLineBytes)

	if err := os.WriteFile(
		filePath,
		[]byte(content),
		0644,
	); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	var stderr bytes.Buffer

	result, err := AnalyzeFile(filePath, &stderr)

	if err == nil {
		t.Fatal("AnalyzeFile() expected error, got nil")
	}

	if result != nil {
		t.Errorf("result = %+v, want nil", result)
	}
}

func TestAnalyzeFileNotFound(t *testing.T) {
	var stderr bytes.Buffer

	result, err := AnalyzeFile(
		"not-exist.log",
		&stderr,
	)

	if err == nil {
		t.Fatal("AnalyzeFile() expected error, got nil")
	}

	if result != nil {
		t.Errorf("result = %+v, want nil", result)
	}
}

func TestAnalyzeFileLimitsReportedErrors(t *testing.T) {
	var stderr bytes.Buffer

	result, err := AnalyzeFile("../../testdata/bad.log", &stderr)
	if err != nil {
		t.Fatalf("AnalyzeFile() error = %v", err)
	}

	if got := strings.Count(stderr.String(), "\n"); got != maxReportedParseErrors {
		t.Errorf("reported errors = %d, want %d", got, maxReportedParseErrors)
	}

	if result.TotalLines() != 9 || result.SkippedLines() != 9 {
		t.Errorf(
			"total = %d, skipped = %d, want 9, 9",
			result.TotalLines(),
			result.SkippedLines(),
		)
	}
}
