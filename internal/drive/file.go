package drive

import "strconv"

const folderMimeType = "application/vnd.google-apps.folder"

type File struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
	Size     string `json:"size"`
}

type listedFile struct {
	File
	Parents []string `json:"parents"`
}

func (f File) ByteSize() int64 {
	n, err := strconv.ParseInt(f.Size, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func (f File) IsFolder() bool {
	return f.MimeType == folderMimeType
}
