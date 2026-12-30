package logparser

import (
	"strings"
	"testing"
)

const validLogLine = `192.168.1.10 - - [28/Dec/2026:09:00:01 +0800] "GET /api/orders?page=2 HTTP/1.1" 200 1832 "-" "Mozilla/5.0" 0.051`

func TestParseLineValid(t *testing.T) {
	entry, err := ParseLine(validLogLine)
	if err != nil {
		t.Fatalf("ParseLine() error = %v", err)
	}

	if entry.Path != "/api/orders" {
		t.Errorf(
			"Path = %q, want %q",
			entry.Path,
			"/api/orders",
		)
	}

	if entry.StatusCode != 200 {
		t.Errorf(
			"StatusCode = %d, want 200",
			entry.StatusCode,
		)
	}

	if entry.Duration != 0.051 {
		t.Errorf(
			"Duration = %v, want 0.051",
			entry.Duration,
		)
	}
}

func TestParseLineBad(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantErrPart string
	}{
		{
			name:        "空行",
			line:        "",
			wantErrPart: "空行",
		},
		{
			name: "状态码不是数字",
			line: strings.Replace(
				validLogLine,
				"200 1832",
				"abc 1832",
				1,
			),
			wantErrPart: "不是数字",
		},
		{
			name: "状态码超出范围",
			line: strings.Replace(
				validLogLine,
				"200 1832",
				"2000 1832",
				1,
			),
			wantErrPart: "超出范围",
		},
		{
			name: "耗时不是数字",
			line: strings.Replace(
				validLogLine,
				"0.051",
				"-",
				1,
			),
			wantErrPart: "不是有效数字",
		},
		{
			name: "耗时是负数",
			line: strings.Replace(
				validLogLine,
				"0.051",
				"-0.500",
				1,
			),
			wantErrPart: "负数",
		},
		{
			name: "耗时是 NaN",
			line: strings.Replace(
				validLogLine,
				"0.051",
				"NaN",
				1,
			),
			wantErrPart: "NaN",
		},
		{
			name: "耗时是 Inf",
			line: strings.Replace(
				validLogLine,
				"0.051",
				"Inf",
				1,
			),
			wantErrPart: "Inf",
		},
		{
			name: "请求行缺少协议",
			line: strings.Replace(
				validLogLine,
				"GET /api/orders?page=2 HTTP/1.1",
				"GET /api/orders?page=2",
				1,
			),
			wantErrPart: "请求行格式错误",
		},
		{
			name: "请求路径为空",
			line: strings.Replace(
				validLogLine,
				"GET /api/orders?page=2 HTTP/1.1",
				"GET  HTTP/1.1",
				1,
			),
			wantErrPart: "请求路径为空",
		},
		{
			name: "请求行是短横线",
			line: strings.Replace(
				validLogLine,
				"GET /api/orders?page=2 HTTP/1.1",
				"-",
				1,
			),
			wantErrPart: "请求行格式错误",
		},
		{
			name:        "日志缺少结束部分",
			line:        `192.168.1.10 - - [28/Dec/2026:09:00:01 +0800] "GET /api/orders HTTP/1.1" 200 1832`,
			wantErrPart: "不完整",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseLine(tt.line)

			if err == nil {
				t.Fatal("ParseLine() expected error, got nil")
			}

			if !strings.Contains(err.Error(), tt.wantErrPart) {
				t.Errorf(
					"error = %q, want it to contain %q",
					err.Error(),
					tt.wantErrPart,
				)
			}
		})
	}
}
