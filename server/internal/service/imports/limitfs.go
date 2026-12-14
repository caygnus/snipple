package imports

import (
	"archive/zip"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"time"

	"github.com/samber/lo"
)

const (
	maxEntryBytes = 64 << 20
	maxTotalBytes = 256 << 20
	maxOpens      = 500
	maxZipEntries = 10_000

	eocdSize      = 22
	eocdMaxBack   = eocdSize + 1<<16
	eocdCountAt   = 10
	eocdCommentAt = 20
	zip64Count    = 0xFFFF
	eocdSignature = "PK\x05\x06"
	opOpen        = "open"
)

var errExportTooLarge = errors.New("imports: export too large")

type limitFS struct {
	zip  *zip.Reader
	name string
	data *io.SectionReader

	opens int
	total int64
}

func openZip(r io.ReaderAt, size int64) (*zip.Reader, error) {
	if size > eocdSize {
		tail := make([]byte, min(size, eocdMaxBack))

		if _, err := r.ReadAt(tail, size-int64(len(tail))); err != nil && !errors.Is(err, io.EOF) {
			return nil, err //nolint:wrapcheck // an unclassified read error is a generic failure
		}

		if n := entryCount(tail); n == zip64Count || n > maxZipEntries {
			return nil, errExportTooLarge
		}
	}

	return zip.NewReader(r, size) //nolint:wrapcheck // a malformed zip is reported by the caller as unreadable
}

func entryCount(tail []byte) int {
	for i := len(tail) - eocdSize; i >= 0; i-- {
		if string(tail[i:i+len(eocdSignature)]) != eocdSignature {
			continue
		}

		if comment := int(binary.LittleEndian.Uint16(tail[i+eocdCommentAt:])); i+eocdSize+comment <= len(tail) {
			return int(binary.LittleEndian.Uint16(tail[i+eocdCountAt:]))
		}
	}

	return 0
}

func newZipFS(zr *zip.Reader) *limitFS { return &limitFS{zip: zr} }

func newFileFS(r io.ReaderAt, size int64, name string) *limitFS {
	if !fs.ValidPath(name) || name == "." {
		name = defaultName
	}

	return &limitFS{name: name, data: io.NewSectionReader(r, 0, size)}
}

func (l *limitFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: opOpen, Path: name, Err: fs.ErrInvalid}
	}

	f, err := l.open(name)
	if err != nil {
		return nil, err
	}

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return f, err //nolint:wrapcheck // the file's own stat error
	}

	l.opens++

	if l.opens > maxOpens || info.Size() < 0 || info.Size() > maxEntryBytes {
		_ = f.Close()

		return nil, &fs.PathError{Op: opOpen, Path: name, Err: errExportTooLarge}
	}

	return &guardedFile{File: f, fs: l}, nil
}

func (l *limitFS) open(name string) (fs.File, error) {
	if l.zip != nil {
		return l.zip.Open(name) //nolint:wrapcheck // fs errors pass through unchanged
	}

	switch name {
	case ".":
		return &rootDir{fs: l}, nil
	case l.name:
		return &plainFile{info: fileInfo{name: l.name, size: l.data.Size()}, SectionReader: io.NewSectionReader(l.data, 0, l.data.Size())}, nil
	}

	return nil, &fs.PathError{Op: opOpen, Path: name, Err: fs.ErrNotExist}
}

type guardedFile struct {
	fs.File

	fs   *limitFS
	read int64
}

func (g *guardedFile) Read(p []byte) (int, error) {
	n, err := g.File.Read(p)
	g.read += int64(n)
	g.fs.total += int64(n)

	if g.read > maxEntryBytes || g.fs.total > maxTotalBytes {
		return 0, errExportTooLarge
	}

	return n, err //nolint:wrapcheck // the underlying reader's own error, including io.EOF
}

type fileInfo struct {
	name string
	size int64
	dir  bool
}

func (i fileInfo) Name() string     { return i.name }
func (i fileInfo) Size() int64      { return i.size }
func (fileInfo) ModTime() time.Time { return time.Time{} }
func (i fileInfo) IsDir() bool      { return i.dir }
func (fileInfo) Sys() any           { return nil }

func (i fileInfo) Mode() fs.FileMode {
	if i.dir {
		return fs.ModeDir | 0o555
	}

	return 0o444
}

type plainFile struct {
	*io.SectionReader

	info fileInfo
}

func (f *plainFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (*plainFile) Close() error                 { return nil }

type rootDir struct {
	fs   *limitFS
	done bool
}

func (*rootDir) Read([]byte) (int, error)   { return 0, io.EOF }
func (*rootDir) Close() error               { return nil }
func (*rootDir) Stat() (fs.FileInfo, error) { return fileInfo{name: ".", dir: true}, nil }

func (d *rootDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if d.done {
		return nil, lo.Ternary(n > 0, io.EOF, nil)
	}

	d.done = true

	return []fs.DirEntry{fs.FileInfoToDirEntry(fileInfo{name: d.fs.name, size: d.fs.data.Size()})}, nil
}
