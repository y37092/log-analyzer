package stats

import "testing"

func TestStatusCounts(t *testing.T) {
	s := New()

	s.Add(500, "/api/orders")
	s.Add(200, "/")
	s.Add(404, "/login")
	s.Add(200, "/api/orders")
	s.Add(301, "/login")
	s.Add(200, "/")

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

	s.Add(200, "/b")
	s.Add(200, "/a")
	s.Add(200, "/b")
	s.Add(200, "/a")
	s.Add(200, "/c")
	s.Add(200, "/")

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

	s.Add(200, "/")
	s.Add(200, "/api/orders")

	result := s.TopPaths(10)

	if len(result) != 2 {
		t.Errorf("len(TopPaths(10)) = %d, want 2", len(result))
	}
}

func TestTopPathsZeroLimit(t *testing.T) {
	s := New()
	s.Add(200, "/")

	result := s.TopPaths(0)

	if len(result) != 0 {
		t.Errorf("len(TopPaths(0)) = %d, want 0", len(result))
	}
}
