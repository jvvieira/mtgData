package importer

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"jvvieira-mtgdata/internal/cardname"
	"jvvieira-mtgdata/internal/domain"

	"golang.org/x/text/encoding/charmap"
)

var expectedHeader = []string{
	"Edicao (PTBR)",
	"Edicao (EN)",
	"Edicao (Sigla)",
	"Card (PT)",
	"Card (EN)",
	"Quantidade",
	"Qualidade (M NM SP MP HP D)",
	"Idioma (BR EN DE ES FR IT JP KO RU TW)",
	"Raridade (M R U C)",
	"Cor (W U B R G M A L)",
	"Extras",
	"Card #",
	"Comentario",
}

// Result is the outcome of parsing a Delver Lens CSV.
type Result struct {
	Items    []domain.InventoryItem
	Warnings []string
}

type mergeKey struct {
	setCode         string
	collectorNumber string
}

// ParseDelverLens reads a Delver Lens/LigaMagic CSV (ISO-8859-1, comma
// delimited) and returns the inventory items. Rows with an invalid quantity are
// skipped and reported as warnings; a bad header is a hard error.
func ParseDelverLens(r io.Reader) (Result, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return Result{}, fmt.Errorf("read csv: %w", err)
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM

	var decoded []byte
	if utf8.Valid(raw) {
		decoded = raw
	} else {
		decoded, err = charmap.ISO8859_1.NewDecoder().Bytes(raw)
		if err != nil {
			return Result{}, fmt.Errorf("decode csv: %w", err)
		}
	}

	cr := csv.NewReader(bytes.NewReader(decoded))
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true

	records, err := cr.ReadAll()
	if err != nil {
		return Result{}, fmt.Errorf("parse csv: %w", err)
	}
	if len(records) == 0 {
		return Result{}, errors.New("csv is empty")
	}

	header := normalizeHeader(records[0])
	if !sameHeader(header, expectedHeader) {
		return Result{}, fmt.Errorf("unexpected csv header: %v", records[0])
	}

	res := Result{}
	index := map[mergeKey]int{} // merge key -> position in res.Items

	for i, row := range records[1:] {
		line := i + 2 // 1-based, header is line 1
		if isEmptyRow(row) {
			continue
		}
		row = padRow(row, len(expectedHeader))

		nameEn := strings.TrimSpace(row[4])
		qtyRaw := strings.TrimSpace(row[5])
		qty := 1
		if qtyRaw != "" {
			parsed, err := strconv.Atoi(qtyRaw)
			if err != nil || parsed < 1 {
				res.Warnings = append(res.Warnings, fmt.Sprintf("line %d: invalid quantity %q for %q", line, row[5], nameEn))
				continue
			}
			qty = parsed
		}

		item := domain.InventoryItem{
			NamePt:          strings.TrimSpace(row[0]),
			SetNameEn:       strings.TrimSpace(row[1]),
			SetCode:         strings.TrimSpace(row[2]),
			NameEn:          nameEn,
			Quantity:        qty,
			Condition:       strings.TrimSpace(row[6]),
			Language:        strings.TrimSpace(row[7]),
			Rarity:          strings.TrimSpace(row[8]),
			Color:           strings.TrimSpace(row[9]),
			Extras:          strings.TrimSpace(row[10]),
			CollectorNumber: strings.TrimSpace(row[11]),
			Comment:         strings.TrimSpace(row[12]),
			NameKey:         cardname.Key(nameEn),
		}

		// Keep Portuguese card name in the right field. (column 3 is Card (PT))
		item.NamePt = strings.TrimSpace(row[3])
		item.SetNamePt = strings.TrimSpace(row[0])
		item.SetNameEn = strings.TrimSpace(row[1])

		normSet := strings.ToLower(strings.TrimSpace(item.SetCode))
		normCollector := strings.ToLower(strings.TrimSpace(item.CollectorNumber))
		item.SetCode = strings.TrimSpace(item.SetCode)
		item.CollectorNumber = strings.TrimSpace(item.CollectorNumber)

		// Merge by printing identity (same physical card).
		// Delver Lens can export DFCs as two face rows; depending on source they may
		// share collector number or use face suffixes (e.g. 91a/91b) / case variants.
		// When collector number is present, set+collector identifies the printing.
		// When missing, fall back to set+nameKey to avoid merging distinct cards.
		key := mergeKey{setCode: normSet, collectorNumber: normCollector}
		if normCollector == "" {
			key.collectorNumber = "name:" + item.NameKey
		}
		if pos, ok := index[key]; ok {
			res.Items[pos].Quantity += item.Quantity
			continue
		}
		// Face-suffix fallback: merge 123a/123b (same printing faces) but do not
		// merge bare "99" with "99b" (different printings in some sets).
		if base, ok := faceCollectorBase(normCollector); ok {
			faceKey := mergeKey{setCode: normSet, collectorNumber: "face:" + base}
			if pos, exists := index[faceKey]; exists {
				res.Items[pos].Quantity += item.Quantity
				continue
			}
			index[faceKey] = len(res.Items)
		}
		index[key] = len(res.Items)
		res.Items = append(res.Items, item)
	}

	return res, nil
}

func normalizeHeader(row []string) []string {
	out := make([]string, len(row))
	for i, v := range row {
		v = strings.TrimPrefix(v, "\uFEFF")
		v = strings.TrimSpace(v)
		out[i] = v
	}
	return out
}

func sameHeader(got, want []string) bool {
	if len(got) < len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func isEmptyRow(row []string) bool {
	for _, v := range row {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

func padRow(row []string, n int) []string {
	if len(row) >= n {
		return row
	}
	out := make([]string, n)
	copy(out, row)
	return out
}

func faceCollectorBase(collector string) (string, bool) {
	if len(collector) < 2 {
		return "", false
	}
	last := collector[len(collector)-1]
	if last < 'a' || last > 'z' {
		return "", false
	}
	base := collector[:len(collector)-1]
	for i := 0; i < len(base); i++ {
		if base[i] < '0' || base[i] > '9' {
			return "", false
		}
	}
	if base == "" {
		return "", false
	}
	return base, true
}
