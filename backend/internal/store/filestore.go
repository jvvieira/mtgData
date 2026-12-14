package store

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
)

// File is a JSON array persisted in a single file. It is safe for concurrent
// use within one process; the v1 backend keeps a single instance per file.
type File[T any] struct {
	path string
	mu   sync.Mutex
}

// New returns a File backed by path. The file does not need to exist.
func New[T any](path string) *File[T] {
	return &File[T]{path: path}
}

// Read returns the stored items. A missing file reads as an empty slice.
func (f *File[T]) Read() ([]T, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.read()
}

// Update loads the items, applies fn and writes the result atomically. A
// corrupt file returns an error and is left untouched.
func (f *File[T]) Update(fn func([]T) ([]T, error)) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	items, err := f.read()
	if err != nil {
		return err
	}
	updated, err := fn(items)
	if err != nil {
		return err
	}
	if updated == nil {
		updated = []T{}
	}
	data, err := json.Marshal(updated)
	if err != nil {
		return err
	}
	return writeAtomic(f.path, data)
}

func (f *File[T]) read() ([]T, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return []T{}, nil
	}
	if err != nil {
		return nil, err
	}
	var items []T
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = []T{}
	}
	return items, nil
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"

	fh, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := fh.Write(data); err != nil {
		fh.Close()
		os.Remove(tmp)
		return err
	}
	if err := fh.Sync(); err != nil {
		fh.Close()
		os.Remove(tmp)
		return err
	}
	if err := fh.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
