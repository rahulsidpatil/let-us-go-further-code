package workload

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"
)

type Job struct {
	ID      int
	Payload string
}

type Result struct {
	JobID  int
	Digest string
}

func process(job Job) Result {
	sum := sha256.Sum256([]byte(job.Payload))
	return Result{JobID: job.ID, Digest: hex.EncodeToString(sum[:])}
}

func Unbounded(ctx context.Context, jobs []Job) ([]Result, error) {
	results := make([]Result, len(jobs))
	var wg sync.WaitGroup

	for i, job := range jobs {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		wg.Add(1)
		go func(i int, job Job) {
			defer wg.Done()
			results[i] = process(job)
		}(i, job)
	}

	wg.Wait()
	return results, nil
}

func Bounded(ctx context.Context, jobs []Job, workers int) ([]Result, error) {
	if workers <= 0 {
		workers = 1
	}

	results := make([]Result, len(jobs))
	jobCh := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobCh {
				select {
				case <-ctx.Done():
					return
				default:
					results[idx] = process(jobs[idx])
				}
			}
		}()
	}

	for i := range jobs {
		select {
		case <-ctx.Done():
			close(jobCh)
			wg.Wait()
			return nil, ctx.Err()
		case jobCh <- i:
		}
	}

	close(jobCh)
	wg.Wait()
	return results, ctx.Err()
}
