package scryfall

import (
	"context"
	"net/url"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

const scryfallDomain = "api.scryfall.com"

// defaultLanguage Nombra el Idioma en que Scryfall Escribe una Carta cuando
// nadie Pide otro.
const defaultLanguage = "en"

type SourceFetcher interface {
	FetchSource(context.Context, string, string) ([]byte, error)
}

// Client Implements Card Metadata using Scryfall's public card Catalog.
type Client struct {
	Fetcher SourceFetcher
	BaseURL string
}

func (c Client) fetch(ctx context.Context, path string, query url.Values) ([]byte, error) {
	base := c.BaseURL
	if base == "" {
		base = "https://api.scryfall.com"
	}
	return c.Fetcher.FetchSource(ctx, scryfallDomain, base+path+"?"+query.Encode())
}

type cardList struct {
	Data    []scryfallCard `json:"data"`
	HasMore bool           `json:"has_more"`
}

type scryfallCard struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	PrintedName     string            `json:"printed_name"`
	Set             string            `json:"set"`
	SetName         string            `json:"set_name"`
	CollectorNumber string            `json:"collector_number"`
	ScryfallURL     string            `json:"scryfall_uri"`
	ImageURIs       map[string]string `json:"image_uris"`
	CardFaces       []scryfallCard    `json:"card_faces"`
}

func metadataOf(card *scryfallCard) model.CardMetadata {
	images := card.ImageURIs
	if len(images) == 0 && len(card.CardFaces) > 0 {
		images = card.CardFaces[0].ImageURIs
	}
	image := images["normal"]
	if image == "" {
		image = images["large"]
	}
	if image == "" {
		image = images["small"]
	}
	return model.CardMetadata{Name: card.Name, PrintedName: card.PrintedName, Edition: card.Set, Image: image, URL: card.ScryfallURL}
}
