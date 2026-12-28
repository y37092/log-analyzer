// genlog 生成模拟的 Nginx 访问日志，供日志分析程序测试使用。
// 日志采用 README 中约定的 timed 格式，即 combined 格式末尾追加 $request_time。
//
// 用法:
//
//	go run ./cmd/genlog <输出文件> <行数>
package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	// randomSeed 是固定的随机种子，保证相同行数每次生成的内容一致，便于复现测试结果。
	randomSeed int64 = 20261228
	// lineLayout 对应 Nginx $time_local 的时间格式。
	lineLayout = "02/Jan/2006:15:04:05 -0700"
)

var (
	// startTime 是第一行日志的时间，固定为东八区时间，不依赖运行环境的时钟和时区。
	startTime = time.Date(2026, time.December, 28, 9, 0, 0, 0, time.FixedZone("CST", 8*60*60))

	// userAgents 是可供随机选取的客户端标识。
	userAgents = [...]string{
		"Mozilla/5.0 (X11; Linux x86_64)",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
		"curl/8.4.0",
		"PostmanRuntime/7.36.0",
	}

	// searchTerms 是搜索接口 q 参数的候选关键词。
	searchTerms = [...]string{
		"golang", "nginx", "database", "monitoring", "metrics",
		"logging", "performance", "api", "orders", "products",
	}
)

func main() {
	if len(os.Args) != 3 {
		printUsage()
		os.Exit(1)
	}

	lineCount, err := strconv.Atoi(os.Args[2])
	if err != nil || lineCount <= 0 {
		printUsage()
		os.Exit(1)
	}

	rng := rand.New(rand.NewSource(randomSeed))
	if err := writeLogs(os.Args[1], lineCount, rng); err != nil {
		fmt.Fprintf(os.Stderr, "生成日志失败: %v\n", err)
		os.Exit(1)
	}
}

// printUsage 将用法说明输出到标准错误。
func printUsage() {
	fmt.Fprintln(os.Stderr, "用法: go run ./cmd/genlog <输出文件> <行数>")
	fmt.Fprintln(os.Stderr, "示例: go run ./cmd/genlog data/access.log 1000000")
}

// chooseStatusCode 按权重随机返回状态码：200 占 90%，404 占 5%，301 占 3%，500 占 2%。
func chooseStatusCode(rng *rand.Rand) int {
	switch n := rng.Intn(100); {
	case n < 90:
		return 200
	case n < 95:
		return 404
	case n < 98:
		return 301
	default:
		return 500
	}
}

// choosePath 按权重随机返回请求路径，使热门路径统计有明显的高低之分。
// 部分路径带有查询参数，用于验证分析程序能否将其归并为同一路径。
//
// 各路径占比：/ 40%，/api/products 22%，/api/orders 15%，/api/users 9%，
// /static/app.css 6%，/static/app.js 4%，/api/search 2.5%，/health 1.5%。
func choosePath(rng *rand.Rand) string {
	switch n := rng.Intn(1000); {
	case n < 400:
		return "/"
	case n < 620:
		return "/api/products"
	case n < 770:
		return fmt.Sprintf("/api/orders?page=%d", 1+rng.Intn(100))
	case n < 860:
		return "/api/users"
	case n < 920:
		return "/static/app.css"
	case n < 960:
		return "/static/app.js"
	case n < 985:
		return fmt.Sprintf("/api/search?q=%s", searchTerms[rng.Intn(len(searchTerms))])
	default:
		return "/health"
	}
}

// generateDuration 随机生成请求耗时，单位为秒，与 Nginx $request_time 一致。
// 92% 为 5～100 毫秒的正常请求，8% 为 500～3000 毫秒的慢请求，
// 慢请求占比超过 5%，因此 P95 会落在慢请求区间。
func generateDuration(rng *rand.Rand) float64 {
	var milliseconds int
	if rng.Intn(100) < 92 {
		milliseconds = 5 + rng.Intn(96)
	} else {
		milliseconds = 500 + rng.Intn(2501)
	}

	return float64(milliseconds) / 1000
}

// generateLogLine 生成一行以换行符结尾的日志。
// sequence 是从 0 开始的行序号，每行时间比上一行晚 1 毫秒；
// 由于时间格式只精确到秒，约每 1000 行共用同一个时间戳。
func generateLogLine(rng *rand.Rand, sequence int) string {
	// 192.0.2.0/24 是 RFC 5737 保留的文档示例网段，不会与真实 IP 冲突。
	clientIP := fmt.Sprintf("192.0.2.%d", 1+rng.Intn(254))
	timestamp := startTime.Add(time.Duration(sequence) * time.Millisecond).Format(lineLayout)
	requestPath := choosePath(rng)
	statusCode := chooseStatusCode(rng)
	bodyBytes := 128 + rng.Intn(8192)
	userAgent := userAgents[rng.Intn(len(userAgents))]
	requestTime := generateDuration(rng)

	return fmt.Sprintf(
		`%s - - [%s] "GET %s HTTP/1.1" %d %d "-" "%s" %.3f`+"\n",
		clientIP,
		timestamp,
		requestPath,
		statusCode,
		bodyBytes,
		userAgent,
		requestTime,
	)
}

// writeLogs 生成 lineCount 行日志并写入 outputPath。
// 父目录不存在时会自动创建，文件已存在时会被覆盖。
func writeLogs(outputPath string, lineCount int, rng *rand.Rand) (retErr error) {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("创建目录: %w", err)
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建文件: %w", err)
	}
	// 关闭文件也可能暴露写入错误，仅在没有更早的错误时通过具名返回值返回。
	defer func() {
		if closeErr := file.Close(); closeErr != nil && retErr == nil {
			retErr = fmt.Errorf("关闭文件: %w", closeErr)
		}
	}()

	// 使用 256 KiB 缓冲区，减少生成大文件时的系统调用次数。
	writer := bufio.NewWriterSize(file, 256*1024)
	for i := 0; i < lineCount; i++ {
		if _, err := writer.WriteString(generateLogLine(rng, i)); err != nil {
			return fmt.Errorf("写入第 %d 行: %w", i+1, err)
		}
	}

	// 将缓冲区中剩余的数据写入文件，否则末尾的日志会丢失。
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("刷新缓冲区: %w", err)
	}

	return nil
}
