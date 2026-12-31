package analyzer

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/y37092/log-analyzer/internal/logparser"
	"github.com/y37092/log-analyzer/internal/stats"
)

const (
	// maxLogLineBytes 限制单行日志最大为 1 MB。
	maxLogLineBytes = 1 << 20

	// maxReportedParseErrors 限制最多输出多少条解析失败的原因，
	// 防止文件格式整个不对时刷屏。
	maxReportedParseErrors = 5
)

// AnalyzeFile 分析指定日志文件。
//
// parseErrorOutput 用于输出解析失败的信息，通常传入 os.Stderr。
//
// 解析失败属于单行错误：记录错误并继续。
// 文件读取失败属于整体错误：立即返回 error，不返回统计结果。
func AnalyzeFile(filePath string, parseErrorOutput io.Writer) (*stats.Statistics, error) {
	if parseErrorOutput == nil {
		parseErrorOutput = io.Discard
	}

	// 1. 打开文件。
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件 %q 失败：%w", filePath, err)
	}
	defer file.Close()

	// 2. 创建 Scanner。
	scanner := bufio.NewScanner(file)

	// 默认 Scanner 的单个 token 最大只有 64 KB。
	// 这里将上限设置为 1 MB，并额外预留换行符空间。
	scanner.Buffer(
		make([]byte, 64*1024),
		maxLogLineBytes+2,
	)

	// 3. 创建统计对象。
	result := stats.New()

	// 4. 逐行读取。
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++

		line := scanner.Text()

		// 5. 解析当前行。
		entry, err := logparser.ParseLine(line)

		if err != nil {
			// 解析错误只影响当前行，不影响整个文件。
			result.AddSkipped()

			// 超过上限后只计数，不再输出原因。
			if result.SkippedLines() > maxReportedParseErrors {
				continue
			}

			if _, writeErr := fmt.Fprintf(
				parseErrorOutput,
				"第 %d 行：%v\n",
				lineNumber,
				err,
			); writeErr != nil {
				return nil, fmt.Errorf(
					"写入第 %d 行的解析错误信息失败：%w",
					lineNumber,
					writeErr,
				)
			}

			continue
		}

		// 6. 将解析成功的数据加入统计。
		result.Add(entry.StatusCode, entry.Path, entry.Duration)
	}

	// 7. 检查读取过程中是否发生错误。
	//
	// 例如：
	// - 文件读取失败
	// - 单行超过 1 MB
	//
	// 发生错误时返回 nil，防止调用方输出不完整统计结果。
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf(
			"读取文件 %q 失败：%w",
			filePath,
			err,
		)
	}

	return result, nil
}
