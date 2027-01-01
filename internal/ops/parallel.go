package ops

import "sync"

const parallelRequests = 8

func forEachParallel(count int, visit func(i int)) {
	var group sync.WaitGroup
	slots := make(chan struct{}, parallelRequests)
	for i := range count {
		slots <- struct{}{}
		group.Go(func() {
			defer func() { <-slots }()
			visit(i)
		})
	}
	group.Wait()
}
