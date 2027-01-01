package drive

import (
	"context"
	"fmt"
	"sync"
)

const parallelSearches = 8

func (c *Client) ListFolders(ctx context.Context, folderIDs []string) (map[string][]File, error) {
	for _, id := range folderIDs {
		if !folderIDPattern.MatchString(id) {
			return nil, fmt.Errorf("drive: %q is not a folder ID", id)
		}
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	listings := make([][]File, len(folderIDs))
	slots := make(chan struct{}, parallelSearches)
	var group sync.WaitGroup
	for i, id := range folderIDs {
		slots <- struct{}{}
		if ctx.Err() != nil {
			break
		}
		group.Go(func() {
			defer func() { <-slots }()
			files, err := c.ListFolder(ctx, id)
			if err != nil {
				cancel(err)
				return
			}
			listings[i] = files
		})
	}
	group.Wait()
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}

	folders := make(map[string][]File, len(folderIDs))
	for i, id := range folderIDs {
		folders[id] = listings[i]
	}
	return folders, nil
}
