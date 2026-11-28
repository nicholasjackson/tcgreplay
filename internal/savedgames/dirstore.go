package savedgames

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/nicholasjackson/tcgreplay/internal/spaces"
)

// DirStore is a Store kept in a folder on the player's own computer: each
// key is a file under Root. Writes are atomic (a temporary file renamed
// into place), a listing reports each file's modification time, and a key
// that would leave Root is refused.
type DirStore struct {
	Root string
}

const tmpPrefix = ".tmp-"

// path is the file for key, or an error for a key that is empty, absolute
// or leaves Root.
func (d DirStore) path(key string) (string, error) {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "\\") {
		return "", fmt.Errorf("savedgames: invalid key %q", key)
	}
	for _, part := range strings.Split(key, "/") {
		if part == "" || part == "." || part == ".." || strings.HasPrefix(part, tmpPrefix) {
			return "", fmt.Errorf("savedgames: invalid key %q", key)
		}
	}
	return filepath.Join(d.Root, filepath.FromSlash(key)), nil
}

// Put writes body to key's file, replacing it atomically.
func (d DirStore) Put(_ context.Context, key string, body []byte, _ spaces.PutOptions) error {
	p, err := d.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), tmpPrefix+"*")
	if err != nil {
		return err
	}
	_, werr := f.Write(body)
	cerr := f.Close()
	if werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(f.Name(), p)
	}
	if werr != nil {
		os.Remove(f.Name())
		return werr
	}
	// Renaming keeps the temporary file's time; stamp the write time so a
	// re-write counts as use.
	now := time.Now()
	return os.Chtimes(p, now, now)
}

// Get reads key's file, or returns spaces.ErrNotFound when there is none.
func (d DirStore) Get(_ context.Context, key string) ([]byte, error) {
	p, err := d.path(key)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", spaces.ErrNotFound, key)
	}
	return b, err
}

// List returns every key under prefix, in key order, on one page, with
// each file's modification time.
func (d DirStore) List(_ context.Context, prefix, _ string) (spaces.ListPage, error) {
	page := spaces.ListPage{Keys: []string{}, ETags: map[string]string{}, Modified: map[string]time.Time{}}
	// Walk only the folder the prefix names, not the whole root.
	start := d.Root
	if i := strings.LastIndex(prefix, "/"); i > 0 {
		p, err := d.path(prefix[:i])
		if err != nil {
			return page, err
		}
		start = p
	}
	err := filepath.WalkDir(start, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if e.IsDir() || strings.HasPrefix(e.Name(), tmpPrefix) {
			return nil
		}
		rel, err := filepath.Rel(d.Root, p)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		if !strings.HasPrefix(key, prefix) {
			return nil
		}
		info, err := e.Info()
		if err != nil {
			return nil
		}
		page.Keys = append(page.Keys, key)
		page.Modified[key] = info.ModTime().UTC()
		return nil
	})
	sort.Strings(page.Keys)
	return page, err
}

// Delete removes the keys' files; a missing file is not an error.
func (d DirStore) Delete(_ context.Context, keys []string) error {
	for _, k := range keys {
		p, err := d.path(k)
		if err != nil {
			return err
		}
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}
