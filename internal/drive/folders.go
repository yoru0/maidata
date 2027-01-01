package drive

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

const foldersPerSearch = 40

func (c *Client) ListFolders(ctx context.Context, folderIDs []string) (map[string][]File, error) {
	for _, id := range folderIDs {
		if !folderIDPattern.MatchString(id) {
			return nil, fmt.Errorf("drive: %q is not a folder ID", id)
		}
	}

	folders := make(map[string][]File, len(folderIDs))
	for group := range slices.Chunk(folderIDs, foldersPerSearch) {
		conditions := make([]string, len(group))
		for i, id := range group {
			conditions[i] = inFolder(id)
		}
		files, err := c.search(ctx, strings.Join(conditions, " or "))
		if err != nil {
			return nil, fmt.Errorf("drive: list %d folders: %w", len(group), err)
		}
		for _, file := range files {
			if len(file.Parents) == 0 {
				return nil, fmt.Errorf("drive: no folder given for %s", file.Name)
			}
			for _, parent := range file.Parents {
				folders[parent] = append(folders[parent], file.File)
			}
		}
	}
	return folders, nil
}

func inFolder(folderID string) string {
	return fmt.Sprintf("'%s' in parents", folderID)
}
