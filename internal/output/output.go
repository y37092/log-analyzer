package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/y37092/log-analyzer/internal/stats"
)

// WriteText 将统计结果写入指定 Writer。
func WriteText(
	w io.Writer,
	result *stats.Statistics,
	topN int,
) error {

	if result == nil {
		return fmt.Errorf("统计结果不能为空")
	}

	// 1. 输出行数和耗时。
	if _, err := fmt.Fprintf(
		w,
		"总行数：%d\n坏行数：%d\n平均耗时：%.3f 秒\nP95 耗时：%.3f 秒\n\n",
		result.TotalLines(),
		result.SkippedLines(),
		result.MeanDuration(),
		result.P95Duration(),
	); err != nil {
		return err
	}

	// 2. 输出状态码统计。
	if _, err := fmt.Fprintln(w, "状态码统计"); err != nil {
		return err
	}

	for _, item := range result.StatusCounts() {
		if _, err := fmt.Fprintf(
			w,
			"%-12d %d\n",
			item.StatusCode,
			item.Count,
		); err != nil {
			return err
		}
	}

	// 3. 输出热门路径。
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(
		w,
		"访问最多的 %d 个路径\n",
		topN,
	); err != nil {
		return err
	}

	for i, item := range result.TopPaths(topN) {
		if _, err := fmt.Fprintf(
			w,
			"%d  %-20s %d\n",
			i+1,
			item.Path,
			item.Count,
		); err != nil {
			return err
		}
	}

	return nil
}

// jsonReport 定义 JSON 输出的结构。
type jsonReport struct {
	TotalLines   int               `json:"total_lines"`
	SkippedLines int               `json:"skipped_lines"`
	MeanSeconds  float64           `json:"mean_seconds"`
	P95Seconds   float64           `json:"p95_seconds"`
	StatusCounts []jsonStatusCount `json:"status_counts"`
	TopPaths     []jsonPathCount   `json:"top_paths"`
}

type jsonStatusCount struct {
	Status int `json:"status"`
	Count  int `json:"count"`
}

type jsonPathCount struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

// WriteJSON 将统计结果以 JSON 格式写入指定 Writer。
func WriteJSON(
	w io.Writer,
	result *stats.Statistics,
	topN int,
) error {
	if result == nil {
		return fmt.Errorf("统计结果不能为空")
	}

	statusCounts := result.StatusCounts()
	topPaths := result.TopPaths(topN)

	// 两个列表用 make 创建，没有数据时输出 []: nil 切片会输出 null。
	report := jsonReport{
		TotalLines:   result.TotalLines(),
		SkippedLines: result.SkippedLines(),
		MeanSeconds:  result.MeanDuration(),
		P95Seconds:   result.P95Duration(),
		StatusCounts: make([]jsonStatusCount, 0, len(statusCounts)),
		TopPaths:     make([]jsonPathCount, 0, len(topPaths)),
	}

	for _, item := range statusCounts {
		report.StatusCounts = append(report.StatusCounts, jsonStatusCount{
			Status: item.StatusCode,
			Count:  item.Count,
		})
	}

	for _, item := range topPaths {
		report.TopPaths = append(report.TopPaths, jsonPathCount{
			Path:  item.Path,
			Count: item.Count,
		})
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	// 路径里的 & < > 原样输出，不转义成 \u0026 这种形式。
	encoder.SetEscapeHTML(false)

	return encoder.Encode(report)
}
