package domain

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCardIdentityFieldsRoundTrip(t *testing.T) {
	in := []any{
		InventoryItem{ID: "i1", ScryfallID: "print-1", OracleID: "oracle-1", SetCode: "lea", CollectorNumber: "161"},
		DeckCard{ID: "c1", ScryfallID: "print-1", OracleID: "oracle-1", SetCode: "lea", CollectorNumber: "161"},
		WishCard{ID: "w1", ScryfallID: "print-1", OracleID: "oracle-1", SetCode: "lea", CollectorNumber: "161"},
	}
	for _, rec := range in {
		b, err := json.Marshal(rec)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		s := string(b)
		for _, key := range []string{`"scryfallId":"print-1"`, `"oracleId":"oracle-1"`} {
			if !strings.Contains(s, key) {
				t.Fatalf("missing %s in %s", key, s)
			}
		}
	}
	var deckCard DeckCard
	if err := json.Unmarshal([]byte(`{"id":"c1","scryfallId":"print-1","oracleId":"oracle-1","setCode":"lea","collectorNumber":"161"}`), &deckCard); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if deckCard.ScryfallID != "print-1" || deckCard.OracleID != "oracle-1" || deckCard.SetCode != "lea" || deckCard.CollectorNumber != "161" {
		t.Fatalf("deckCard = %+v", deckCard)
	}
}
