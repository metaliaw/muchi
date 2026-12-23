package scryfall

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

// maxPrintPages Bounds the walk over a card's printings: Scryfall pages them 175 at a
// time, and no card has anywhere near ten pages.
const maxPrintPages = 10

// CardPrints Lists every printing of a card. The whole list is read, or the call
// fails: a print is tagged for certain when its edition has only one, and a missing
// page could make an ambiguous edition look certain.
func (c Client) CardPrints(ctx context.Context, name string) ([]model.CardPrint, error) {
	var cards []scryfallCard
	for page := 1; ; page++ {
		if page > maxPrintPages {
			return nil, fmt.Errorf("scryfall: more than %d pages of prints for %q", maxPrintPages, name)
		}
		query := url.Values{
			"q":      {fmt.Sprintf(`!%q`, name)},
			"unique": {"prints"},
		}
		if page > 1 {
			query.Set("page", strconv.Itoa(page))
		}
		body, err := c.fetch(ctx, "/cards/search", query)
		if err != nil {
			return nil, err
		}
		var result cardList
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}
		cards = append(cards, result.Data...)
		if !result.HasMore {
			break
		}
	}
	result := cardList{Data: cards}
	prints := make([]model.CardPrint, 0, len(result.Data))
	for index := range result.Data {
		metadata := metadataOf(&result.Data[index])
		if metadata.Image == "" {
			continue
		}
		prints = append(prints, model.CardPrint{
			Edition:         strings.ToLower(result.Data[index].Set),
			EditionName:     strings.ToLower(result.Data[index].SetName),
			CollectorNumber: strings.ToLower(result.Data[index].CollectorNumber),
			Image:           metadata.Image,
			ScryfallID:      result.Data[index].ID,
		})
	}
	return prints, nil
}
