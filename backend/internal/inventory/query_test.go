package inventory

import (
	"testing"

	"jvvieira-mtgdata/internal/domain"
)

func floatPtr(v float64) *float64 { return &v }

func sampleItems() []domain.InventoryItem {
	return []domain.InventoryItem{
		{ID: "1", NameEn: "Plains", NameKey: "plains", SetCode: "lea", Quantity: 4, Color: "W", Colors: []string{"W"}, CMC: floatPtr(0), TypeLine: "Basic Land — Plains"},
		{ID: "2", NameEn: "Island", NameKey: "island", SetCode: "lea", Quantity: 2, Color: "U", Colors: []string{"U"}, CMC: floatPtr(0)},
		{ID: "3", NameEn: "Watery Grave", NameKey: "watery grave", SetCode: "grn", Quantity: 1, Color: "L", Colors: []string{}, CMC: floatPtr(0), TypeLine: "Land — Island Swamp"},
		{ID: "4", NameEn: "Sol Ring", NameKey: "sol ring", SetCode: "cmr", Quantity: 3, Color: "A", Colors: []string{}, CMC: floatPtr(1)},
		{ID: "5", NameEn: "Deathrite Shaman", NameKey: "deathrite shaman", SetCode: "ema", Quantity: 1, Color: "M", Colors: []string{"B", "G"}, CMC: floatPtr(1)},
		{ID: "6", NameEn: "Architects of Will", NameKey: "architects of will", SetCode: "arb", Quantity: 2, Color: "M", Colors: []string{"U", "B", "R"}, CMC: floatPtr(4)},
		{ID: "7", NameEn: "Unenriched Card", NameKey: "unenriched card", SetCode: "xxx", Quantity: 5, Color: "M", Colors: nil, CMC: nil},
	}
}

func TestSearchMatchesPartialName(t *testing.T) {
	rows, total := Query(sampleItems(), Params{Q: "will"})
	if total != 1 || len(rows) != 1 || rows[0].NameEn != "Architects of Will" {
		t.Fatalf("total=%d rows=%v", total, names(rows))
	}
}

func TestLocationFilterExactMatch(t *testing.T) {
	items := []domain.InventoryItem{
		{ID: "1", LocationID: "a", NameEn: "A", NameKey: "a", SetCode: "x", Quantity: 1},
		{ID: "2", LocationID: "b", NameEn: "B", NameKey: "b", SetCode: "x", Quantity: 1},
		{ID: "3", LocationID: "a", NameEn: "C", NameKey: "c", SetCode: "x", Quantity: 1},
	}
	rows, total := Query(items, Params{LocationID: "a"})
	if total != 2 || len(rows) != 2 {
		t.Fatalf("total=%d rows=%v", total, rows)
	}
	if rows[0].LocationID != "a" || rows[1].LocationID != "a" {
		t.Fatalf("rows=%v", rows)
	}
}

func TestColorFilterContainsMulticolor(t *testing.T) {
	rows, total := Query(sampleItems(), Params{Colors: []string{"W"}})
	// Plains has W; Unenriched Card is CSV "M" with no colors (unknown multicolor) so it matches any WUBRG.
	if total != 2 {
		t.Fatalf("total=%d rows=%v", total, names(rows))
	}
	rows, total = Query(sampleItems(), Params{Colors: []string{"B"}})
	// Deathrite (B,G) + Architects (U,B,R) + Unenriched (M unknown)
	if total != 3 {
		t.Fatalf("total=%d rows=%v", total, names(rows))
	}
	// unenriched CSV "M" should match any selected color
	rows, total = Query(sampleItems(), Params{Colors: []string{"G"}})
	got := names(rows)
	// Deathrite (B,G) + Unenriched (M unknown)
	if total != 2 {
		t.Fatalf("total=%d rows=%v", total, got)
	}
	_ = rows
}

func TestColorFilterLandAndColorless(t *testing.T) {
	rows, total := Query(sampleItems(), Params{Colors: []string{"L"}})
	if total != 1 || rows[0].NameEn != "Watery Grave" {
		t.Fatalf("total=%d rows=%v", total, names(rows))
	}
	rows, total = Query(sampleItems(), Params{Colors: []string{"C"}})
	if total != 1 || rows[0].NameEn != "Sol Ring" {
		t.Fatalf("total=%d rows=%v", total, names(rows))
	}
}

func TestQuantityAndCMCRanges(t *testing.T) {
	minQ, maxQ := 2, 4
	rows, total := Query(sampleItems(), Params{MinQty: &minQ, MaxQty: &maxQ})
	if total != 4 {
		t.Fatalf("total=%d rows=%v", total, names(rows))
	}
	minC, maxC := 1.0, 1.0
	rows, total = Query(sampleItems(), Params{MinCMC: &minC, MaxCMC: &maxC})
	if total != 2 {
		t.Fatalf("total=%d rows=%v", total, names(rows))
	}
	_ = rows
}

func TestSortsByNameColorSetQuantityCMC(t *testing.T) {
	rows, _ := Query(sampleItems(), Params{Sort: "name", Dir: "asc", PageSize: 100})
	if rows[0].NameEn != "Architects of Will" {
		t.Fatalf("first=%s", rows[0].NameEn)
	}
	rows, _ = Query(sampleItems(), Params{Sort: "quantity", Dir: "desc", PageSize: 100})
	if rows[0].Quantity != 5 || rows[1].Quantity != 4 {
		t.Fatalf("qty order=%v", quantities(rows))
	}
	rows, _ = Query(sampleItems(), Params{Sort: "cmc", Dir: "asc", PageSize: 100})
	if rows[0].CMC == nil || *rows[0].CMC != 0 {
		t.Fatalf("first cmc=%v", rows[0].CMC)
	}
	if rows[len(rows)-1].CMC != nil {
		t.Fatalf("last should be nil cmc, got %v", rows[len(rows)-1].CMC)
	}
	rows, _ = Query(sampleItems(), Params{Sort: "cmc", Dir: "desc", PageSize: 100})
	if rows[len(rows)-1].CMC != nil {
		t.Fatalf("nil cmc should be last in desc too, got %v", rows[len(rows)-1].CMC)
	}
	rows, _ = Query(sampleItems(), Params{Sort: "set", Dir: "asc", PageSize: 100})
	if rows[0].SetCode != "arb" {
		t.Fatalf("first set=%s", rows[0].SetCode)
	}
	rows, _ = Query(sampleItems(), Params{Sort: "color", Dir: "asc", PageSize: 100})
	// W(Plains)=0, U(Island)=1, multicolor/unknown=6, colorless(Sol Ring)=7, land(Watery Grave)=8
	gotNames := names(rows)
	if gotNames[0] != "Plains" || gotNames[1] != "Island" {
		t.Fatalf("color sort=%v", gotNames)
	}
	if gotNames[len(gotNames)-1] != "Watery Grave" {
		t.Fatalf("last color sort=%v", gotNames)
	}
}

func TestSortByCollectorNumber(t *testing.T) {
	items := []domain.InventoryItem{
		{ID: "1", NameEn: "Card Ten", NameKey: "card ten", SetCode: "lea", CollectorNumber: "10", Quantity: 1},
		{ID: "2", NameEn: "Card Two", NameKey: "card two", SetCode: "lea", CollectorNumber: "2", Quantity: 1},
		{ID: "3", NameEn: "Card Two A", NameKey: "card two a", SetCode: "lea", CollectorNumber: "2a", Quantity: 1},
		{ID: "4", NameEn: "Card Special", NameKey: "card special", SetCode: "lea", CollectorNumber: "S1", Quantity: 1},
	}
	rows, total := Query(items, Params{Sort: "collector", Dir: "asc", PageSize: 100})
	if total != 4 {
		t.Fatalf("total=%d", total)
	}
	got := names(rows)
	want := []string{"Card Two", "Card Two A", "Card Ten", "Card Special"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("asc order=%v want=%v", got, want)
		}
	}
	rows, _ = Query(items, Params{Sort: "collector", Dir: "desc", PageSize: 100})
	if rows[0].NameEn != "Card Special" || rows[3].NameEn != "Card Two" {
		t.Fatalf("desc order=%v", names(rows))
	}
}

func TestPaginationReturnsTotal(t *testing.T) {
	items := sampleItems()
	rows, total := Query(items, Params{Sort: "name", Dir: "asc", Page: 2, PageSize: 2})
	if total != len(items) {
		t.Fatalf("total=%d want %d", total, len(items))
	}
	if len(rows) != 2 {
		t.Fatalf("len=%d", len(rows))
	}
	all, _ := Query(items, Params{Sort: "name", Dir: "asc", Page: 1, PageSize: 100})
	if rows[0].ID != all[2].ID || rows[1].ID != all[3].ID {
		t.Fatalf("page2=%v all=%v", names(rows), names(all))
	}
}

func TestSummaryCountsWholeInventory(t *testing.T) {
	totalCards, distinctNames := Summary(sampleItems())
	if totalCards != 18 {
		t.Fatalf("totalCards=%d", totalCards)
	}
	if distinctNames != 7 {
		t.Fatalf("distinctNames=%d", distinctNames)
	}
}

func names(items []domain.InventoryItem) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.NameEn
	}
	return out
}
func quantities(items []domain.InventoryItem) []int {
	out := make([]int, len(items))
	for i, it := range items {
		out[i] = it.Quantity
	}
	return out
}
