package catalog

import (
	"context"
	"fmt"

	"github.com/yoru0/maidata/internal/archive"
	"github.com/yoru0/maidata/internal/drive"
)

type FolderLister interface {
	ListFolder(ctx context.Context, folderID string) ([]drive.File, error)
}

func ListPacks(ctx context.Context, client FolderLister, folderID string) ([]drive.File, error) {
	files, err := client.ListFolder(ctx, folderID)
	if err != nil {
		return nil, err
	}
	var packs []drive.File
	for _, file := range files {
		if archive.IsArchive(file.Name) {
			packs = append(packs, file)
		}
	}
	if len(packs) == 0 {
		return nil, fmt.Errorf("drive folder %s has no .adx or .zip files", folderID)
	}
	return packs, nil
}
