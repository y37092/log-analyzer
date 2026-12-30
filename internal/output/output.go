package output

import (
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

	// 1. 输出状态码统计。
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

	// 2. 输出热门路径。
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
