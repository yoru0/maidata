package catalog

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/yoru0/maidata/internal/drive"
)

const doNotDownload = "do not download"

func ListVersions(ctx context.Context, client FolderLister, folderID string) ([]drive.File, error) {
	files, err := client.ListFolder(ctx, folderID)
	if err != nil {
		return nil, err
	}
	var versions []drive.File
	for _, file := range files {
		if file.IsFolder() && !strings.Contains(strings.ToLower(file.Name), doNotDownload) {
			versions = append(versions, file)
		}
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("drive folder %s has no version folders", folderID)
	}
	slices.SortFunc(versions, func(a, b drive.File) int { return strings.Compare(a.Name, b.Name) })
	return versions, nil
}
