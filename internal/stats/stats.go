package stats

import "sort"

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
func (s *Statistics) Add(statusCode int, path string) {
	// 兼容直接使用零值 Statistics 的情况。
	if s.statusCounts == nil {
		s.statusCounts = make(map[int]int)
	}

	if s.pathCounts == nil {
		s.pathCounts = make(map[string]int)
	}

	s.statusCounts[statusCode]++
	s.pathCounts[path]++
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
