package workload

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func makeJobs(n int) []Job {
	jobs := make([]Job, n)
	for i := range jobs {
		jobs[i] = Job{ID: i, Payload: fmt.Sprintf("order-%06d", i)}
	}
	return jobs
}

func TestBounded(t *testing.T) {
	jobs := makeJobs(100)
	results, err := Bounded(context.Background(), jobs, 8)
	if err != nil {
		t.Fatalf("Bounded returned error: %v", err)
	}
	if len(results) != len(jobs) {
		t.Fatalf("got %d results, want %d", len(results), len(jobs))
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()

	jobs := makeJobs(10000)
	_, err := Bounded(ctx, jobs, 4)
	if err == nil {
		t.Fatalf("expected cancellation error")
	}
}

func BenchmarkUnbounded(b *testing.B) {
	jobs := makeJobs(5000)
	ctx := context.Background()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Unbounded(ctx, jobs); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBounded(b *testing.B) {
	jobs := makeJobs(5000)
	ctx := context.Background()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Bounded(ctx, jobs, 16); err != nil {
			b.Fatal(err)
		}
	}
}
