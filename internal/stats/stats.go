package stats

import (
	"slices"
	"sort"
)

// StatusCount 表示某个状态码及其出现次数。
type StatusCount struct {
	StatusCode int
	Count      int
}

// PathCount 表示某个路径及其访问次数。
type PathCount struct {
	Path  string
	Count int
}

// Statistics 保存日志统计数据。
type Statistics struct {
	statusCounts map[int]int
	pathCounts   map[string]int

	// durations 只保存每条有效日志的耗时（秒），用于计算 P95。
	durations []float64
	// durationSum 是耗时总和，用于计算平均值。
	durationSum float64

	// skippedLines 是解析失败而跳过的行数。
	skippedLines int
}

// New 创建一个新的统计对象。
func New() *Statistics {
	return &Statistics{
		statusCounts: make(map[int]int),
		pathCounts:   make(map[string]int),
	}
}

// Add 添加一条解析成功的日志。
//
// 不保存完整日志，只增加对应的计数。
func (s *Statistics) Add(statusCode int, path string, duration float64) {
	// 兼容直接使用零值 Statistics 的情况。
	if s.statusCounts == nil {
		s.statusCounts = make(map[int]int)
	}

	if s.pathCounts == nil {
		s.pathCounts = make(map[string]int)
	}

	s.statusCounts[statusCode]++
	s.pathCounts[path]++
	s.durations = append(s.durations, duration)
	s.durationSum += duration
}

// AddSkipped 记录一条解析失败而被跳过的日志。
func (s *Statistics) AddSkipped() {
	s.skippedLines++
}

// SkippedLines 返回坏行数。
func (s *Statistics) SkippedLines() int {
	if s == nil {
		return 0
	}

	return s.skippedLines
}

// TotalLines 返回总行数，即有效行数与坏行数之和。
func (s *Statistics) TotalLines() int {
	if s == nil {
		return 0
	}

	return len(s.durations) + s.skippedLines
}

// MeanDuration 返回平均耗时，单位为秒。没有数据时返回 0。
func (s *Statistics) MeanDuration() float64 {
	if s == nil || len(s.durations) == 0 {
		return 0
	}

	return s.durationSum / float64(len(s.durations))
}

// P95Duration 返回 P95 耗时，单位为秒。没有数据时返回 0。
//
// 定义：耗时从小到大排序后，取第 ceil(数量 × 95%) 个。
func (s *Statistics) P95Duration() float64 {
	if s == nil || len(s.durations) == 0 {
		return 0
	}

	// 在副本上排序，查询方法不改变统计对象的内部状态。
	sorted := slices.Clone(s.durations)
	slices.Sort(sorted)

	// 用整数运算向上取整，避免 0.95 无法精确表示带来的误差。
	// rank 从 1 开始数，下标要减 1：
	// 1 条取第 1 个，10 条取第 10 个，20 条取第 19 个。
	rank := (len(sorted)*95 + 99) / 100

	return sorted[rank-1]
}

// StatusCounts 返回按状态码从小到大排序的统计结果。
func (s *Statistics) StatusCounts() []StatusCount {
	if s == nil {
		return nil
	}

	result := make([]StatusCount, 0, len(s.statusCounts))

	for statusCode, count := range s.statusCounts {
		result = append(result, StatusCount{
			StatusCode: statusCode,
			Count:      count,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].StatusCode < result[j].StatusCode
	})

	return result
}

// TopPaths 返回访问次数最多的前 limit 个路径。
//
// 排序规则：
// 1. 访问次数从大到小。
// 2. 访问次数相同时，路径按字典序从小到大。
//
// limit 大于路径总数时，返回全部路径。
func (s *Statistics) TopPaths(limit int) []PathCount {
	if s == nil || limit <= 0 {
		return nil
	}

	result := make([]PathCount, 0, len(s.pathCounts))

	for path, count := range s.pathCounts {
		result = append(result, PathCount{
			Path:  path,
			Count: count,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Count != result[j].Count {
			return result[i].Count > result[j].Count
		}

		return result[i].Path < result[j].Path
	})

	if limit < len(result) {
		result = result[:limit]
	}

	return result
}
