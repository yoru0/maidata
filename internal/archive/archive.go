package archive

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

var ErrExists = errors.New("already exists")

func IsArchive(name string) bool {
	ext := filepath.Ext(name)
	return strings.EqualFold(ext, ".adx") || strings.EqualFold(ext, ".zip")
}

func Extract(ctx context.Context, src, destDir string) (dir string, err error) {
	reader, err := zip.OpenReader(src)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", src, err)
	}
	defer reader.Close()

	names, err := entryNames(reader.File)
	if err != nil {
		return "", fmt.Errorf("%s: %w", src, err)
	}
	base := destDir
	top, ok := commonFolder(reader.File, names)
	if !ok {
		archiveName := filepath.Base(src)
		top = strings.TrimSuffix(archiveName, filepath.Ext(archiveName))
		base = filepath.Join(destDir, top)
	}
	folder := filepath.Join(destDir, top)
	if _, err := os.Lstat(folder); err == nil {
		return "", fmt.Errorf("%s: folder %s %w", filepath.Base(src), folder, ErrExists)
	}

	defer func() {
		if err != nil {
			os.RemoveAll(folder)
		}
	}()
	for i, entry := range reader.File {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := extractEntry(entry, filepath.Join(base, filepath.FromSlash(names[i]))); err != nil {
			return "", fmt.Errorf("extract %s: %w", names[i], err)
		}
	}
	return folder, nil
}

func Pack(ctx context.Context, srcDir, dest string) error {
	if _, err := os.Lstat(dest); err == nil {
		return fmt.Errorf("%s %w", dest, ErrExists)
	}
	return Repack(ctx, srcDir, dest)
}

func Repack(ctx context.Context, srcDir, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(dest), ".pack-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if err := writePack(ctx, temp, srcDir); err != nil {
		temp.Close()
		return fmt.Errorf("pack %s: %w", srcDir, err)
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), dest)
}

func SongFolders(src string) ([]string, error) {
	reader, err := zip.OpenReader(src)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", src, err)
	}
	defer reader.Close()

	names, err := entryNames(reader.File)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", src, err)
	}
	top, hasTop := commonFolder(reader.File, names)
	var folders []string
	for _, name := range names {
		if hasTop {
			name = strings.TrimPrefix(strings.TrimPrefix(name, top), "/")
		}
		folder, _, nested := strings.Cut(name, "/")
		if nested && !slices.Contains(folders, folder) {
			folders = append(folders, folder)
		}
	}
	return folders, nil
}

func entryNames(entries []*zip.File) ([]string, error) {
	if len(entries) == 0 {
		return nil, errors.New("archive is empty")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		name := entry.Name
		if entry.NonUTF8 {
			name = decodeName(name)
		}
		name = path.Clean(strings.ReplaceAll(name, `\`, "/"))
		if !filepath.IsLocal(filepath.FromSlash(name)) {
			return nil, fmt.Errorf("unsafe path %q", name)
		}
		names[i] = name
	}
	return names, nil
}

func commonFolder(entries []*zip.File, names []string) (string, bool) {
	top, _, _ := strings.Cut(names[0], "/")
	for i, name := range names {
		first, _, nested := strings.Cut(name, "/")
		if first != top || (!nested && !entries[i].FileInfo().IsDir()) {
			return "", false
		}
	}
	return top, top != "."
}

func extractEntry(entry *zip.File, target string) error {
	if entry.FileInfo().IsDir() {
		return os.MkdirAll(target, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	in, err := entry.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func writePack(ctx context.Context, out io.Writer, srcDir string) error {
	writer := zip.NewWriter(out)
	root := filepath.Dir(srcDir)
	err := filepath.WalkDir(srcDir, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			return nil
		}
		name, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		return packFile(writer, file, filepath.ToSlash(name))
	})
	if err != nil {
		return err
	}
	return writer.Close()
}

func packFile(writer *zip.Writer, file, name string) error {
	in, err := os.Open(file)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: packMethod(name)})
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return err
}

func packMethod(name string) uint16 {
	switch strings.ToLower(path.Ext(name)) {
	case ".mp3", ".ogg", ".png", ".jpg", ".jpeg", ".mp4":
		return zip.Store
	}
	return zip.Deflate
}
