package ops

import (
	"context"
	"errors"
	"sync"

	"github.com/yoru0/maidata/internal/drive"
)

const parallelRequests = 3

func forEachParallel(ctx context.Context, count int, visit func(ctx context.Context, i int) error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var group sync.WaitGroup
	slots := make(chan struct{}, parallelRequests)
	for i := range count {
		slots <- struct{}{}
		if ctx.Err() != nil {
			break
		}
		group.Go(func() {
			defer func() { <-slots }()
			if err := visit(ctx, i); errors.Is(err, drive.ErrBlocked) {
				cancel(err)
			}
		})
	}
	group.Wait()
	return context.Cause(ctx)
}
