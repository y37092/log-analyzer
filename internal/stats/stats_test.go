package stats

import (
	"slices"
	"testing"
)

func TestStatusCounts(t *testing.T) {
	s := New()

	s.Add(500, "/api/orders", 0.01)
	s.Add(200, "/", 0.01)
	s.Add(404, "/login", 0.01)
	s.Add(200, "/api/orders", 0.01)
	s.Add(301, "/login", 0.01)
	s.Add(200, "/", 0.01)

	result := s.StatusCounts()

	if len(result) != 4 {
		t.Fatalf("len(StatusCounts()) = %d, want 4", len(result))
	}

	want := []StatusCount{
		{StatusCode: 200, Count: 3},
		{StatusCode: 301, Count: 1},
		{StatusCode: 404, Count: 1},
		{StatusCode: 500, Count: 1},
	}

	for i := range want {
		if result[i] != want[i] {
			t.Errorf(
				"result[%d] = %+v, want %+v",
				i,
				result[i],
				want[i],
			)
		}
	}
}

func TestTopPaths(t *testing.T) {
	s := New()

	s.Add(200, "/b", 0.01)
	s.Add(200, "/a", 0.01)
	s.Add(200, "/b", 0.01)
	s.Add(200, "/a", 0.01)
	s.Add(200, "/c", 0.01)
	s.Add(200, "/", 0.01)

	result := s.TopPaths(3)

	want := []PathCount{
		{Path: "/a", Count: 2},
		{Path: "/b", Count: 2},
		{Path: "/", Count: 1},
	}

	if len(result) != len(want) {
		t.Fatalf(
			"len(TopPaths()) = %d, want %d",
			len(result),
			len(want),
		)
	}

	for i := range want {
		if result[i] != want[i] {
			t.Errorf(
				"result[%d] = %+v, want %+v",
				i,
				result[i],
				want[i],
			)
		}
	}
}

func TestTopPathsLimitGreaterThanTotal(t *testing.T) {
	s := New()

	s.Add(200, "/", 0.01)
	s.Add(200, "/api/orders", 0.01)

	result := s.TopPaths(10)

	if len(result) != 2 {
		t.Errorf("len(TopPaths(10)) = %d, want 2", len(result))
	}
}

func TestTopPathsZeroLimit(t *testing.T) {
	s := New()
	s.Add(200, "/", 0.01)

	result := s.TopPaths(0)

	if len(result) != 0 {
		t.Errorf("len(TopPaths(0)) = %d, want 0", len(result))
	}
}

func TestP95Duration(t *testing.T) {
	tests := []struct {
		name  string
		count int
		want  float64
	}{
		{name: "没有数据", count: 0, want: 0},
		{name: "1 条取第 1 个", count: 1, want: 1},
		{name: "10 条取第 10 个", count: 10, want: 10},
		{name: "19 条取第 19 个", count: 19, want: 19},
		{name: "20 条取第 19 个", count: 20, want: 19},
		{name: "21 条取第 20 个", count: 21, want: 20},
		{name: "100 条取第 95 个", count: 100, want: 95},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New()

			// 耗时为 1 到 count，从大到小添加，确保结果依赖排序。
			for i := tt.count; i >= 1; i-- {
				s.Add(200, "/", float64(i))
			}

			if got := s.P95Duration(); got != tt.want {
				t.Errorf("P95Duration() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestP95DurationKeepsOrder(t *testing.T) {
	s := New()
	s.Add(200, "/", 3)
	s.Add(200, "/", 1)
	s.Add(200, "/", 2)

	s.P95Duration()

	want := []float64{3, 1, 2}
	if !slices.Equal(s.durations, want) {
		t.Errorf("durations = %v, want %v", s.durations, want)
	}
}

func TestMeanDuration(t *testing.T) {
	s := New()

	if got := s.MeanDuration(); got != 0 {
		t.Errorf("empty MeanDuration() = %v, want 0", got)
	}

	// 这些值能用二进制精确表示，可以直接比较。
	s.Add(200, "/", 0.25)
	s.Add(200, "/", 0.5)
	s.Add(200, "/", 1.5)

	if got := s.MeanDuration(); got != 0.75 {
		t.Errorf("MeanDuration() = %v, want 0.75", got)
	}
}

func TestLineCounts(t *testing.T) {
	s := New()

	s.AddSkipped()
	s.Add(200, "/", 0.5)
	s.AddSkipped()
	s.Add(200, "/", 0.5)
	s.Add(200, "/", 0.5)

	if got := s.SkippedLines(); got != 2 {
		t.Errorf("SkippedLines() = %d, want 2", got)
	}

	if got := s.TotalLines(); got != 5 {
		t.Errorf("TotalLines() = %d, want 5", got)
	}

	// 坏行不参与耗时统计。
	if got := s.MeanDuration(); got != 0.5 {
		t.Errorf("MeanDuration() = %v, want 0.5", got)
	}

	if got := s.P95Duration(); got != 0.5 {
		t.Errorf("P95Duration() = %v, want 0.5", got)
	}
}

func TestZeroValueStatistics(t *testing.T) {
	var s Statistics
	s.Add(200, "/", 0.5)

	if got := s.TotalLines(); got != 1 {
		t.Errorf("TotalLines() = %d, want 1", got)
	}

	wantStatus := []StatusCount{{StatusCode: 200, Count: 1}}
	if got := s.StatusCounts(); !slices.Equal(got, wantStatus) {
		t.Errorf("StatusCounts() = %+v, want %+v", got, wantStatus)
	}

	wantPaths := []PathCount{{Path: "/", Count: 1}}
	if got := s.TopPaths(1); !slices.Equal(got, wantPaths) {
		t.Errorf("TopPaths(1) = %+v, want %+v", got, wantPaths)
	}
}
