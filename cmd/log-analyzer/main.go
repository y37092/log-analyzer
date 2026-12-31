package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/y37092/log-analyzer/internal/analyzer"
	"github.com/y37092/log-analyzer/internal/output"
)

const (
	defaultTopN = 10

	formatTable = "table"
	formatJSON  = "json"
)

// options 保存检查通过的命令行参数。
type options struct {
	filePath string
	topN     int
	format   string
}

// parseOptions 解析并检查所有命令行参数。
//
// 参数有问题时，原因和用法已经写入 stderr，调用方不需要再打印。
// 用户传入 -h 时打印用法并返回 flag.ErrHelp。
func parseOptions(args []string, stderr io.Writer) (options, error) {
	var opts options

	// ContinueOnError 让 Parse 返回 error，而不是直接退出程序，便于测试。
	fs := flag.NewFlagSet("log-analyzer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "用法: go run ./cmd/log-analyzer -file <日志文件> [-top N] [-format table|json]")
		fmt.Fprintln(stderr, "示例: go run ./cmd/log-analyzer -file testdata/sample.log -top 3 -format json")
		fmt.Fprintln(stderr, "参数:")
		fs.PrintDefaults()
	}

	fs.StringVar(&opts.filePath, "file", "", "日志文件，必填")
	fs.IntVar(&opts.topN, "top", defaultTopN, "显示访问最多的前几个路径，必须是正整数")
	fs.StringVar(&opts.format, "format", formatTable, "输出格式，table 或 json")

	// Parse 失败时会自己打印原因和用法，例如 -top abc 或未知参数。
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}

	if err := validateOptions(opts, fs.Args()); err != nil {
		fmt.Fprintf(stderr, "参数错误: %v\n", err)
		fs.Usage()
		return options{}, err
	}

	return opts, nil
}

// validateOptions 检查参数取值，extraArgs 是解析后剩余的多余参数。
func validateOptions(opts options, extraArgs []string) error {
	if len(extraArgs) > 0 {
		return fmt.Errorf("有多余的参数 %q", extraArgs)
	}

	if opts.filePath == "" {
		return errors.New("必须用 -file 指定日志文件")
	}

	if opts.topN <= 0 {
		return fmt.Errorf("-top 必须是正整数，实际是 %d", opts.topN)
	}

	if opts.format != formatTable && opts.format != formatJSON {
		return fmt.Errorf("-format 只能是 table 或 json，实际是 %q", opts.format)
	}

	return nil
}

// run 执行整个程序。
//
// 返回值：
// 0 表示成功。
// 1 表示失败。
func run(args []string, stdout io.Writer, stderr io.Writer) int {
	// 1. 检查所有参数，全部通过后才开始读文件。
	opts, err := parseOptions(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}

	if err != nil {
		return 1
	}

	// 2. 分析日志文件。
	//
	// 前几条解析失败的原因由 analyzer 写入 stderr。
	// 文件读取失败时返回 error。
	result, err := analyzer.AnalyzeFile(opts.filePath, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "日志分析失败: %v\n", err)
		return 1
	}

	// 3. 输出统计结果。
	//
	// 只有整个文件读取成功后，才会执行这里。
	write := output.WriteText
	if opts.format == formatJSON {
		write = output.WriteJSON
	}

	if err := write(stdout, result, opts.topN); err != nil {
		fmt.Fprintf(stderr, "输出统计结果失败: %v\n", err)
		return 1
	}

	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
