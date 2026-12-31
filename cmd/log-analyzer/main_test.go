package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const sampleFile = "../../testdata/sample.log"

func TestRunFailure(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{"不带参数", nil, "必须用 -file"},
		{"top 为 0", []string{"-file", sampleFile, "-top", "0"}, "正整数"},
		{"top 不是数字", []string{"-file", sampleFile, "-top", "abc"}, "-top"},
		{"多余的参数", []string{"-file", sampleFile, "hello"}, "多余的参数"},
		{"昨天的用法", []string{sampleFile, "3"}, "多余的参数"},
		// 文件不存在，但应该先报 -format 的错，说明检查参数在读文件之前。
		{"格式不支持", []string{"-file", "not-exist.log", "-format", "xml"}, "-format 只能是"},
		{"文件不存在", []string{"-file", "not-exist.log"}, "日志分析失败"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			if code := run(tt.args, &stdout, &stderr); code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}

			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty", stdout.String())
			}

			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}

	if !strings.Contains(stderr.String(), "用法") {
		t.Errorf("stderr = %q, want usage", stderr.String())
	}
}

func TestRunSuccess(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if code := run([]string{"-file", sampleFile}, &stdout, &stderr); code != 0 {
		t.Fatalf("table exit code = %d, stderr = %q", code, stderr.String())
	}

	if !strings.Contains(stdout.String(), "P95 耗时：1.830 秒") {
		t.Errorf("stdout = %q, want P95 1.830", stdout.String())
	}

	stdout.Reset()

	if code := run([]string{"-file", sampleFile, "-top", "3", "-format", "json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("json exit code = %d, stderr = %q", code, stderr.String())
	}

	if !json.Valid(stdout.Bytes()) {
		t.Errorf("stdout is not valid JSON: %q", stdout.String())
	}
}
