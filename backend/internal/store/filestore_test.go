package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestReadMissingReturnsEmpty(t *testing.T) {
	f := New[int](filepath.Join(t.TempDir(), "missing.json"))

	got, err := f.Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("len(Read) = %d, want 0", len(got))
	}
}

func TestUpdatePersistsAcrossInstances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "items.json")

	err := New[int](path).Update(func(items []int) ([]int, error) {
		return append(items, 42), nil
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := New[int](path).Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(got) != 1 || got[0] != 42 {
		t.Errorf("Read = %v, want [42]", got)
	}
}

func TestCorruptJSONReturnsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "items.json")
	corrupt := []byte("{")
	if err := os.WriteFile(path, corrupt, 0o644); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}

	f := New[int](path)
	if _, err := f.Read(); err == nil {
		t.Error("Read of corrupt JSON returned nil error")
	}
	if err := f.Update(func(items []int) ([]int, error) {
		return append(items, 1), nil
	}); err == nil {
		t.Error("Update of corrupt JSON returned nil error")
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file after failed Update: %v", err)
	}
	if !bytes.Equal(got, corrupt) {
		t.Errorf("file changed after failed Update: got %q, want %q", got, corrupt)
	}
}

func TestNoTempFilesLeft(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "items.json")

	err := New[string](path).Update(func(items []string) ([]string, error) {
		return append(items, "card"), nil
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	matches, err := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if err != nil {
		t.Fatalf("Glob: %v", err)
	}
	if len(matches) != 0 {
		t.Errorf("temp files left behind: %v", matches)
	}
}
