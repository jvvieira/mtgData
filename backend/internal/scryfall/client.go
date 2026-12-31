package scryfall

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Card struct {
	ID              string   `json:"id"`
	OracleID        string   `json:"oracleId"`
	Name            string   `json:"name"`
	Set             string   `json:"set"`
	CollectorNumber string   `json:"collectorNumber"`
	CMC             float64  `json:"cmc"`
	Colors          []string `json:"colors"`
	Rarity          string   `json:"rarity"`
	TypeLine        string   `json:"typeLine"`
	ImageThumb      string   `json:"imageThumb"`
	ImageGrid       string   `json:"imageGrid"`
	// FaceImages holds the normal-size image URL of each face for two-sided cards
	// (front/back), in Scryfall's card_faces order.
	FaceImages      []string `json:"faceImages,omitempty"`
}

type Client interface {
	Autocomplete(ctx context.Context, q string) ([]string, error)
	Search(ctx context.Context, q string) ([]Card, error)
	CardBySetNumber(ctx context.Context, set, number string) (Card, error)
	CardByName(ctx context.Context, name string) (Card, error)
}

type NotFoundError struct {
	Query string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("scryfall: not found: %s", e.Query)
}

func IsNotFound(err error) bool {
	var nf *NotFoundError
	return errors.As(err, &nf)
}

type HTTPClient struct {
	baseURL string
	http    *http.Client
	mu      sync.Mutex
	last    time.Time
}

func NewHTTP(baseURL string) *HTTPClient {
	return &HTTPClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *HTTPClient) waitRateLimit() {
	c.mu.Lock()
	defer c.mu.Unlock()
	const minGap = 100 * time.Millisecond
	if !c.last.IsZero() {
		wait := minGap - time.Since(c.last)
		if wait > 0 {
			time.Sleep(wait)
		}
	}
	c.last = time.Now()
}

func (c *HTTPClient) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	c.waitRateLimit()
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "mtgdata/1.0 (card-collection-app)")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return &NotFoundError{Query: u}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("scryfall: %s: status %d", u, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type autocompleteResponse struct {
	Data []string `json:"data"`
}

func (c *HTTPClient) Autocomplete(ctx context.Context, q string) ([]string, error) {
	var resp autocompleteResponse
	if err := c.getJSON(ctx, "/cards/autocomplete", url.Values{"q": {q}}, &resp); err != nil {
		return nil, err
	}
	if resp.Data == nil {
		return []string{}, nil
	}
	return resp.Data, nil
}

type searchResponse struct {
	Data []cardPayload `json:"data"`
}

func (c *HTTPClient) Search(ctx context.Context, q string) ([]Card, error) {
	var resp searchResponse
	if err := c.getJSON(ctx, "/cards/search", url.Values{"q": {q}, "unique": {"prints"}}, &resp); err != nil {
		return nil, err
	}
	out := make([]Card, 0, len(resp.Data))
	for _, p := range resp.Data {
		out = append(out, p.toCard())
	}
	return out, nil
}

func (c *HTTPClient) CardBySetNumber(ctx context.Context, set, number string) (Card, error) {
	var p cardPayload
	path := "/cards/" + url.PathEscape(strings.ToLower(set)) + "/" + url.PathEscape(number)
	if err := c.getJSON(ctx, path, nil, &p); err != nil {
		return Card{}, err
	}
	return p.toCard(), nil
}

func (c *HTTPClient) CardByName(ctx context.Context, name string) (Card, error) {
	var p cardPayload
	err := c.getJSON(ctx, "/cards/named", url.Values{"exact": {name}}, &p)
	if err == nil {
		return p.toCard(), nil
	}
	// Fallback: fuzzy name match (helps punctuation/apostrophe variants).
	if IsNotFound(err) {
		var p2 cardPayload
		if err2 := c.getJSON(ctx, "/cards/named", url.Values{"fuzzy": {name}}, &p2); err2 == nil {
			return p2.toCard(), nil
		}
		// Final fallback: search by exact-name query and take first result.
		cards, err3 := c.Search(ctx, "!\""+name+"\"")
		if err3 == nil && len(cards) > 0 {
			return cards[0], nil
		}
	}
	return Card{}, err
}

type cardPayload struct {
	ID              string            `json:"id"`
	OracleID        string            `json:"oracle_id"`
	Name            string            `json:"name"`
	Set             string            `json:"set"`
	CollectorNumber string            `json:"collector_number"`
	CMC             float64           `json:"cmc"`
	Colors          []string          `json:"colors"`
	Rarity          string            `json:"rarity"`
	TypeLine        string            `json:"type_line"`
	ImageURIs       map[string]string `json:"image_uris"`
	CardFaces       []cardFacePayload `json:"card_faces"`
}

type cardFacePayload struct {
	ImageURIs map[string]string `json:"image_uris"`
}

func (p cardPayload) toCard() Card {
	thumb, grid := imageURIs(p.ImageURIs)
	var faceThumb, faceGrid string
	var faceImages []string
	for _, face := range p.CardFaces {
		t, g := imageURIs(face.ImageURIs)
		if faceThumb == "" {
			faceThumb = t
		}
		if faceGrid == "" {
			faceGrid = g
		}
		if g != "" {
			faceImages = append(faceImages, g)
		}
	}
	if thumb == "" && grid == "" {
		thumb, grid = faceThumb, faceGrid
	}
	if len(faceImages) < 2 {
		faceImages = nil
	}
	colors := p.Colors
	if colors == nil {
		colors = []string{}
	}
	return Card{
		ID:              p.ID,
		OracleID:        p.OracleID,
		Name:            p.Name,
		Set:             p.Set,
		CollectorNumber: p.CollectorNumber,
		CMC:             p.CMC,
		Colors:          colors,
		Rarity:          p.Rarity,
		TypeLine:        p.TypeLine,
		ImageThumb:      thumb,
		ImageGrid:       grid,
		FaceImages:      faceImages,
	}
}

func imageURIs(m map[string]string) (thumb, grid string) {
	if m == nil {
		return "", ""
	}
	thumb = m["small"]
	if thumb == "" {
		thumb = m["normal"]
	}
	grid = m["normal"]
	if grid == "" {
		grid = m["large"]
	}
	if grid == "" {
		grid = m["small"]
	}
	return thumb, grid
}
