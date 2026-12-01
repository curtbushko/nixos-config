package workflow

import (
	"context"
	"errors"
	"sync"
)

type parallelExecutor interface{ Parallelism() int }

func parallelism(executor Executor) int {
	if configured, ok := executor.(parallelExecutor); ok {
		if n := configured.Parallelism(); n > 0 && n <= 32 {
			return n
		}
	}
	return 2
}
func parallel(ctx context.Context, count, limit int, work func(int) error) error {
	if limit == 1 {
		for i := 0; i < count; i++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := work(i); err != nil {
				return err
			}
		}
		return nil
	}
	semaphore := make(chan struct{}, limit)
	errs := make([]error, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
				errs[i] = work(i)
			case <-ctx.Done():
				errs[i] = ctx.Err()
			}
		}(i)
	}
	wg.Wait()
	return errors.Join(errs...)
}
