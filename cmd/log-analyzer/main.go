package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/y37092/log-analyzer/internal/analyzer"
	"github.com/y37092/log-analyzer/internal/output"
)

const defaultTopN = 10

// printUsage 输出用法说明。
func printUsage(w io.Writer) {
	fmt.Fprintln(w, "用法: go run ./cmd/log-analyzer <日志文件> [N]")
	fmt.Fprintln(w, "示例: go run ./cmd/log-analyzer testdata/sample.log 3")
}

// run 执行整个程序。
//
// 返回值：
// 0 表示成功。
// 1 表示失败。
func run(args []string, stdout io.Writer, stderr io.Writer) int {
	// 1. 检查参数个数。
	if len(args) < 1 || len(args) > 2 {
		printUsage(stderr)
		return 1
	}

	// 2. 设置默认 N。
	topN := defaultTopN

	// 3. 如果用户指定了 N, 则解析并验证。
	if len(args) == 2 {
		n, err := strconv.Atoi(args[1])

		if err != nil || n <= 0 {
			printUsage(stderr)
			return 1
		}

		topN = n
	}

	// 4. 分析日志文件。
	//
	// 解析失败的信息由 analyzer 写入 stderr。
	// 文件读取失败时返回 error。
	result, err := analyzer.AnalyzeFile(args[0], stderr)

	if err != nil {
		fmt.Fprintf(stderr, "日志分析失败: %v\n", err)
		return 1
	}

	// 5. 输出统计结果。
	//
	// 只有整个文件读取成功后，才会执行这里。
	if err := output.WriteText(stdout, result, topN); err != nil {
		fmt.Fprintf(stderr, "输出统计结果失败: %v\n", err)
		return 1
	}

	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
