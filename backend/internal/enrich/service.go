package enrich

import (
	"context"
	"strings"

	"jvvieira-mtgdata/internal/cardname"
	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/scryfall"
	"jvvieira-mtgdata/internal/store"
)

type Service struct {
	items  *store.File[domain.InventoryItem]
	decks  *store.File[domain.Deck]
	wishes *store.File[domain.WishList]
	client scryfall.Client
}

func New(items *store.File[domain.InventoryItem], decks *store.File[domain.Deck], wishes *store.File[domain.WishList], client scryfall.Client) *Service {
	return &Service{items: items, decks: decks, wishes: wishes, client: client}
}

func (s *Service) EnrichInventory(ctx context.Context) (enriched, remaining int, err error) {
	err = s.items.Update(func(items []domain.InventoryItem) ([]domain.InventoryItem, error) {
		for i := range items {
			if items[i].Enriched {
				continue
			}
			card, ok := s.lookupInventory(ctx, items[i])
			if !ok {
				remaining++
				continue
			}
			applyCardToItem(&items[i], card)
			enriched++
		}
		return items, nil
	})
	return enriched, remaining, err
}

func (s *Service) lookupInventory(ctx context.Context, it domain.InventoryItem) (scryfall.Card, bool) {
	set := strings.TrimSpace(it.SetCode)
	num := strings.TrimSpace(it.CollectorNumber)
	if set != "" && num != "" {
		card, err := s.client.CardBySetNumber(ctx, set, num)
		if err == nil {
			return card, true
		}
	}
	name := strings.TrimSpace(it.NameEn)
	if name == "" {
		name = strings.TrimSpace(it.NamePt)
	}
	if name != "" {
		card, err := s.client.CardByName(ctx, name)
		if err == nil {
			return card, true
		}
	}
	return scryfall.Card{}, false
}

func applyCardToItem(it *domain.InventoryItem, c scryfall.Card) {
	cmc := c.CMC
	it.CMC = &cmc
	it.Colors = append([]string{}, c.Colors...)
	it.ImageSmall = c.ImageThumb
	it.ImageNormal = c.ImageGrid
	if c.Rarity != "" {
		it.Rarity = c.Rarity
	}
	if c.TypeLine != "" {
		it.TypeLine = c.TypeLine
	}
	if c.Set != "" {
		it.SetCode = c.Set
	}
	if c.CollectorNumber != "" {
		it.CollectorNumber = c.CollectorNumber
	}
	if c.Name != "" {
		it.NameEn = c.Name
		it.NameKey = cardname.Key(c.Name)
	} else if it.NameKey == "" {
		it.NameKey = cardname.Key(it.NameEn)
	}
	it.Enriched = true
}

func (s *Service) ResolveDeckCards(ctx context.Context) (resolved, remaining int, err error) {
	err = s.decks.Update(func(decks []domain.Deck) ([]domain.Deck, error) {
		cache := map[string]*scryfall.Card{}
		for di := range decks {
			for ci := range decks[di].Cards {
				card := decks[di].Cards[ci]
				if strings.TrimSpace(card.ImageSmall) != "" {
					continue
				}
				name := strings.TrimSpace(card.NameEN)
				if name == "" {
					remaining++
					continue
				}
				key := cardname.Key(name)
				cached, seen := cache[key]
				if !seen {
					found, err := s.client.CardByName(ctx, name)
					if err != nil {
						cache[key] = nil
						remaining++
						continue
					}
					cache[key] = &found
					cached = &found
				}
				if cached == nil {
					remaining++
					continue
				}
				decks[di].Cards[ci].ImageSmall = cached.ImageThumb
				if cached.Name != "" {
					decks[di].Cards[ci].NameEN = cached.Name
					decks[di].Cards[ci].NameKey = cardname.Key(cached.Name)
				} else {
					decks[di].Cards[ci].NameKey = key
				}
				resolved++
			}
		}
		return decks, nil
	})
	return resolved, remaining, err
}

func (s *Service) ResolveWishCards(ctx context.Context) (resolved, remaining int, err error) {
	err = s.wishes.Update(func(lists []domain.WishList) ([]domain.WishList, error) {
		cache := map[string]*scryfall.Card{}
		for li := range lists {
			for ci := range lists[li].Cards {
				card := lists[li].Cards[ci]
				if strings.TrimSpace(card.ImageSmall) != "" {
					continue
				}
				name := strings.TrimSpace(card.NameEN)
				if name == "" {
					remaining++
					continue
				}
				key := cardname.Key(name)
				cached, seen := cache[key]
				if !seen {
					found, err := s.client.CardByName(ctx, name)
					if err != nil {
						cache[key] = nil
						remaining++
						continue
					}
					cache[key] = &found
					cached = &found
				}
				if cached == nil {
					remaining++
					continue
				}
				lists[li].Cards[ci].ImageSmall = cached.ImageThumb
				if cached.Name != "" {
					lists[li].Cards[ci].NameEN = cached.Name
					lists[li].Cards[ci].NameKey = cardname.Key(cached.Name)
				} else {
					lists[li].Cards[ci].NameKey = key
				}
				resolved++
			}
		}
		return lists, nil
	})
	return resolved, remaining, err
}
