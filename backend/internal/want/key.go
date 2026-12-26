package want

import (
	"jvvieira-mtgdata/internal/cardname"
)

// CardKey returns the key used to join owned cards against needed cards in
// want lists. Oracle ID takes precedence so any printing of the same card
// matches; records without an Oracle ID fall back to the normalized name key.
func CardKey(oracleID, nameKey, name string) string {
	if oracleID != "" {
		return "o:" + oracleID
	}
	return "n:" + nameKeyOf(nameKey, name)
}

func nameKeyOf(nameKey, name string) string {
	if key := cardname.Key(nameKey); key != "" {
		return key
	}
	return cardname.Key(name)
}
