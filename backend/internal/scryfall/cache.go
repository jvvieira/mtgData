package scryfall

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type cacheFile struct {
	Autocomplete map[string][]string `json:"autocomplete"`
	SetNumber    map[string]Card     `json:"setNumber"`
	Name         map[string]Card     `json:"name"`
	Search       map[string][]Card   `json:"search"`
}

func emptyCache() cacheFile {
	return cacheFile{
		Autocomplete: map[string][]string{},
		SetNumber:    map[string]Card{},
		Name:         map[string]Card{},
		Search:       map[string][]Card{},
	}
}

type CachedClient struct {
	inner Client
	path  string
	mu    sync.Mutex
	data  cacheFile
}

func NewCached(inner Client, path string) *CachedClient {
	c := &CachedClient{inner: inner, path: path, data: emptyCache()}
	_ = c.load()
	return c
}

func (c *CachedClient) load() error {
	b, err := os.ReadFile(c.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			c.data = emptyCache()
			return nil
		}
		return err
	}
	if len(b) == 0 {
		c.data = emptyCache()
		return nil
	}
	var d cacheFile
	if err := json.Unmarshal(b, &d); err != nil {
		return err
	}
	if d.Autocomplete == nil {
		d.Autocomplete = map[string][]string{}
	}
	if d.SetNumber == nil {
		d.SetNumber = map[string]Card{}
	}
	if d.Name == nil {
		d.Name = map[string]Card{}
	}
	if d.Search == nil {
		d.Search = map[string][]Card{}
	}
	c.data = d
	return nil
}

func (c *CachedClient) save() error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c.data, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(c.path), ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, c.path)
}

func norm(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func setNumberKey(set, number string) string {
	return norm(set) + ":" + strings.TrimSpace(number)
}

func (c *CachedClient) Autocomplete(ctx context.Context, q string) ([]string, error) {
	key := norm(q)
	c.mu.Lock()
	if v, ok := c.data.Autocomplete[key]; ok {
		c.mu.Unlock()
		return append([]string{}, v...), nil
	}
	c.mu.Unlock()

	v, err := c.inner.Autocomplete(ctx, q)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.data.Autocomplete[key] = append([]string{}, v...)
	_ = c.save()
	c.mu.Unlock()
	return v, nil
}

func (c *CachedClient) Search(ctx context.Context, q string) ([]Card, error) {
	key := norm(q)
	c.mu.Lock()
	if v, ok := c.data.Search[key]; ok {
		out := make([]Card, len(v))
		copy(out, v)
		c.mu.Unlock()
		return out, nil
	}
	c.mu.Unlock()

	v, err := c.inner.Search(ctx, q)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	out := make([]Card, len(v))
	copy(out, v)
	c.data.Search[key] = out
	_ = c.save()
	c.mu.Unlock()
	return v, nil
}

func (c *CachedClient) CardBySetNumber(ctx context.Context, set, number string) (Card, error) {
	key := setNumberKey(set, number)
	c.mu.Lock()
	if v, ok := c.data.SetNumber[key]; ok {
		c.mu.Unlock()
		return v, nil
	}
	c.mu.Unlock()

	v, err := c.inner.CardBySetNumber(ctx, set, number)
	if err != nil {
		return Card{}, err
	}
	c.mu.Lock()
	c.data.SetNumber[key] = v
	_ = c.save()
	c.mu.Unlock()
	return v, nil
}

func (c *CachedClient) CardByName(ctx context.Context, name string) (Card, error) {
	key := norm(name)
	c.mu.Lock()
	if v, ok := c.data.Name[key]; ok {
		c.mu.Unlock()
		return v, nil
	}
	c.mu.Unlock()

	v, err := c.inner.CardByName(ctx, name)
	if err != nil {
		return Card{}, err
	}
	c.mu.Lock()
	c.data.Name[key] = v
	_ = c.save()
	c.mu.Unlock()
	return v, nil
}
