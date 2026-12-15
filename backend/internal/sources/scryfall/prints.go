package scryfall

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

func (c Client) CardPrints(ctx context.Context, name string) ([]model.CardPrint, error) {
	query := url.Values{
		"q":      {fmt.Sprintf(`!%q`, name)},
		"unique": {"prints"},
	}
	body, err := c.fetch(ctx, "/cards/search", query)
	if err != nil {
		return nil, err
	}
	var result cardList
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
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
		})
	}
	return prints, nil
}
