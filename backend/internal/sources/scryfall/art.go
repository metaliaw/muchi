package scryfall

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

func (c Client) CardMetadata(ctx context.Context, request model.CardMetadataRequest) (model.CardMetadata, error) {
	return c.findArt(ctx, request)
}

func (c Client) findArt(ctx context.Context, request model.CardMetadataRequest) (model.CardMetadata, error) {
	if request.Edition != "" {
		query := fmt.Sprintf(`!%q set:%s`, request.Name, request.Edition)
		if request.Foil {
			query += " is:foil"
		}
		card, err := c.onlyCard(ctx, "/cards/search", url.Values{"q": {query}, "unique": {"prints"}})
		if err == nil && card != nil {
			return metadataOf(card), nil
		}
	}
	if request.Language != "" {
		return c.artFromSearch(ctx, request)
	}
	card, err := c.firstCard(ctx, "/cards/named", url.Values{"fuzzy": {request.Name}})
	if err != nil {
		return model.CardMetadata{}, missingAsNotFound(err)
	}
	if card == nil {
		return model.CardMetadata{}, model.ErrCardNotFound
	}
	return metadataOf(card), nil
}

func (c Client) onlyCard(ctx context.Context, path string, query url.Values) (*scryfallCard, error) {
	body, err := c.fetch(ctx, path, query)
	if err != nil {
		return nil, err
	}
	var result cardList
	if err := json.Unmarshal(body, &result); err != nil || len(result.Data) != 1 {
		return nil, err
	}
	return &result.Data[0], nil
}

func (c Client) artFromSearch(ctx context.Context, request model.CardMetadataRequest) (model.CardMetadata, error) {
	card, err := c.firstCard(ctx, "/cards/search", url.Values{
		"q":                    {fmt.Sprintf(`lang:%s %q`, request.Language, request.Name)},
		"include_multilingual": {"true"},
		"unique":               {"cards"},
	})
	if err != nil {
		return model.CardMetadata{}, missingAsNotFound(err)
	}
	if card == nil {
		return model.CardMetadata{}, model.ErrCardNotFound
	}
	return metadataOf(card), nil
}
