// Package media is the shared media volume: downloaded audio, frames and thumbnails keyed by path.
package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var (
	// ErrTooLarge is returned by Put when the stream passes maxBytes.
	ErrTooLarge = errors.New("media: too large")
	// ErrBadKey is returned for a key with .. or a leading slash.
	ErrBadKey = errors.New("media: bad key")
)

// Store keeps files under one directory.
type Store struct{ dir string }

// New returns a store rooted at dir.
func New(dir string) *Store { return &Store{dir: dir} }

// path joins key onto the directory, refusing keys that could leave it.
func (s *Store) path(key string) (string, error) {
	if key == "" || strings.HasPrefix(key, "/") || slices.Contains(strings.Split(key, "/"), "..") {
		return "", fmt.Errorf("%w: %q", ErrBadKey, key)
	}

	return filepath.Join(s.dir, filepath.FromSlash(key)), nil
}

// Path is the file path of key, for ffmpeg and the fetcher.
func (s *Store) Path(key string) (string, error) { return s.path(key) }

// Put writes r to key atomically (temp file, then rename); past maxBytes it fails with ErrTooLarge and leaves nothing.
func (s *Store) Put(ctx context.Context, key string, r io.Reader, maxBytes int64) (int64, error) {
	dest, err := s.path(key)
	if err != nil {
		return 0, err
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
		return 0, fmt.Errorf("media: create dir: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(dest), ".put-*")
	if err != nil {
		return 0, fmt.Errorf("media: temp file: %w", err)
	}

	defer func() { _ = os.Remove(tmp.Name()) }()

	n, err := io.Copy(tmp, io.LimitReader(&ctxReader{ctx: ctx, r: r}, maxBytes+1))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		return n, fmt.Errorf("media: write: %w", err)
	}

	if n > maxBytes {
		return n, ErrTooLarge
	}

	if err := os.Rename(tmp.Name(), dest); err != nil {
		return n, fmt.Errorf("media: rename: %w", err)
	}

	return n, nil
}

// Open opens the file at key.
func (s *Store) Open(key string) (*os.File, error) {
	p, err := s.path(key)
	if err != nil {
		return nil, err
	}

	f, err := os.Open(p) //nolint:gosec // the path is built from a validated key
	if err != nil {
		return nil, fmt.Errorf("media: open: %w", err)
	}

	return f, nil
}

// Delete removes a key or a key prefix such as items/<id>/. A missing key is not an error.
func (s *Store) Delete(prefix string) error {
	p, err := s.path(strings.TrimSuffix(prefix, "/"))
	if err != nil {
		return err
	}

	if err := os.RemoveAll(p); err != nil {
		return fmt.Errorf("media: delete: %w", err)
	}

	return nil
}

// Sweep removes files under prefix last modified before now-olderThan, and returns how many.
func (s *Store) Sweep(olderThan time.Duration, prefix string) (int, error) {
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0, nil
		}

		return 0, fmt.Errorf("media: open root: %w", err)
	}

	defer func() { _ = root.Close() }()

	start, err := s.startDir(prefix)
	if err != nil {
		return 0, err
	}

	cutoff := time.Now().Add(-olderThan)
	removed := 0

	err = fs.WalkDir(root.FS(), start, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return skipMissing(err)
		}

		if info, infoErr := d.Info(); !d.IsDir() && infoErr == nil && info.ModTime().Before(cutoff) && root.Remove(path) == nil {
			removed++
		}

		return nil
	})
	if err != nil {
		return removed, fmt.Errorf("media: sweep: %w", err)
	}

	return removed, nil
}

// startDir is the directory a sweep walks from, inside the root.
func (s *Store) startDir(prefix string) (string, error) {
	if prefix == "" {
		return ".", nil
	}

	if _, err := s.path(prefix); err != nil {
		return "", err
	}

	return strings.TrimSuffix(prefix, "/"), nil
}

// skipMissing ignores a directory that is not there yet.
func skipMissing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return err
}

// ctxReader stops a long copy when ctx ends.
type ctxReader struct {
	ctx context.Context //nolint:containedctx // a reader wrapper lives as long as one copy
	r   io.Reader
}

func (c *ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err //nolint:wrapcheck // the context's own error
	}

	return c.r.Read(p) //nolint:wrapcheck // the underlying reader's error
}
