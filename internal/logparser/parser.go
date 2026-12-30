package logparser

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// LogEntry 表示从一行 Nginx 日志中提取的数据。
type LogEntry struct {
	Path       string
	StatusCode int
	Duration   float64
}

// ParseLine 解析一行 Nginx timed 格式日志。
//
// 只提取：
//   - 请求路径（去掉查询参数）
//   - HTTP 状态码
//   - 请求耗时
//
// 不负责打印、退出程序或读取文件。
func ParseLine(line string) (LogEntry, error) {
	var entry LogEntry

	// 1. 检查空行。
	line = strings.TrimSpace(line)
	if line == "" {
		return entry, fmt.Errorf("空行")
	}

	// 2. 按双引号切分。
	//
	// 正常日志有 6 个双引号，因此切分后应该有 7 段：
	//
	// parts[0] 前缀（IP、时间等）
	// parts[1] 请求行
	// parts[2] 状态码、响应字节数
	// parts[3] Referer
	// parts[4] 分隔部分
	// parts[5] User-Agent
	// parts[6] 请求耗时
	//
	// Nginx 会将字段中的双引号转义为 \x22，
	// 因此这里可以直接使用双引号切分。
	parts := strings.Split(line, "\"")

	if len(parts) != 7 {
		return entry, fmt.Errorf("日志行不完整：预期6个双引号，实际有 %d 个", len(parts)-1)
	}

	// 3. 解析请求行。
	requestLine := strings.TrimSpace(parts[1])

	// 特别检查 GET  HTTP/1.1 这种路径为空的情况。
	literalParts := strings.Split(requestLine, " ")
	if len(literalParts) == 3 && strings.TrimSpace(literalParts[1]) == "" {
		return entry, fmt.Errorf("请求路径为空")
	}

	// Fields 可以处理连续空格和制表符。
	requestParts := strings.Fields(requestLine)

	if len(requestParts) != 3 {
		return entry, fmt.Errorf(
			"请求行格式错误：必须包含方法、路径、协议三部分，实际有 %d 部分",
			len(requestParts),
		)
	}

	path := requestParts[1]
	if path == "" {
		return entry, fmt.Errorf("请求路径为空")
	}

	// 4. 去掉查询参数。
	path, _, _ = strings.Cut(path, "?")

	if path == "" {
		return entry, fmt.Errorf("去掉查询参数后请求路径为空")
	}

	entry.Path = path

	// 5. 解析状态码。
	statusFields := strings.Fields(parts[2])

	if len(statusFields) == 0 {
		return entry, fmt.Errorf("日志行不完整：缺少状态码")
	}

	statusCode, err := strconv.Atoi(statusFields[0])
	if err != nil {
		return entry, fmt.Errorf("状态码 %q 不是数字", statusFields[0])
	}

	if statusCode < 100 || statusCode > 599 {
		return entry, fmt.Errorf("状态码 %d 超出范围(100~599)", statusCode)
	}

	// 状态码后面应该还有响应字节数字段。
	// 不检查该字段的内容，只检查日志结构是否完整。
	if len(statusFields) < 2 {
		return entry, fmt.Errorf("日志行不完整：缺少响应字节数字段")
	}

	entry.StatusCode = statusCode

	// 6. 解析请求耗时。
	durationFields := strings.Fields(parts[6])

	if len(durationFields) == 0 {
		return entry, fmt.Errorf("日志行不完整：缺少请求耗时")
	}

	duration, err := strconv.ParseFloat(durationFields[0], 64)
	if err != nil {
		return entry, fmt.Errorf("耗时 %q 不是有效数字", durationFields[0])
	}

	// ParseFloat 可以成功解析 NaN 和 Inf，因此需要额外检查。
	if math.IsNaN(duration) {
		return entry, fmt.Errorf("耗时不能是NaN")
	}

	if math.IsInf(duration, 0) {
		return entry, fmt.Errorf("耗时不能是Inf")
	}

	if duration < 0 {
		return entry, fmt.Errorf("耗时不能是负数：%v", duration)
	}

	// 保存解析后的耗时
	entry.Duration = duration

	return entry, nil
}
