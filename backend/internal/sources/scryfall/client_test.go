package scryfall

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/sources/fetch"
)

type fakeFetcher struct {
	replies [][]byte
	targets []string
}

func (f *fakeFetcher) FetchSource(_ context.Context, _, target string) ([]byte, error) {
	f.targets = append(f.targets, target)
	reply := f.replies[0]
	f.replies = f.replies[1:]
	return reply, nil
}

func TestScryfallReturnsArt(t *testing.T) {
	fetcher := &fakeFetcher{replies: [][]byte{
		[]byte(`{"data":[{"name":"Sol Ring","printed_name":"Anillo solar","scryfall_uri":"https://scryfall.com/card/x","image_uris":{"normal":"https://cards.scryfall.io/sol.jpg"}}]}`),
	}}
	provider := Client{Fetcher: fetcher}

	metadata, err := provider.CardMetadata(context.Background(), model.CardMetadataRequest{Name: "Anillo", Language: "es"})

	if err != nil || metadata.Image != "https://cards.scryfall.io/sol.jpg" {
		t.Fatalf("CardMetadata() metadata=%#v err=%v", metadata, err)
	}
}

func TestScryfallListsPrintImages(t *testing.T) {
	fetcher := &fakeFetcher{replies: [][]byte{
		[]byte(`{"data":[{"id":"id-263","set":"C21","collector_number":"263","image_uris":{"normal":"https://cards.scryfall.io/c21-263.jpg"}},{"id":"id-264","set":"C21","collector_number":"264","image_uris":{"normal":"https://cards.scryfall.io/c21-264.jpg"}}]}`),
	}}
	provider := Client{Fetcher: fetcher}

	prints, err := provider.CardPrints(context.Background(), "Sol Ring")

	if err != nil || len(prints) != 2 {
		t.Fatalf("CardPrints() prints=%#v err=%v", prints, err)
	}
	if prints[0].ScryfallID != "id-263" || prints[1].ScryfallID != "id-264" {
		t.Fatalf("scryfall ids=%q and %q", prints[0].ScryfallID, prints[1].ScryfallID)
	}
	if prints[0].Edition != "c21" || prints[0].CollectorNumber != "263" || prints[0].Image != "https://cards.scryfall.io/c21-263.jpg" {
		t.Fatalf("first print=%#v", prints[0])
	}
	if !strings.Contains(fetcher.targets[0], "%21%22Sol+Ring%22") || !strings.Contains(fetcher.targets[0], "unique=prints") {
		t.Fatalf("target=%q", fetcher.targets[0])
	}
}

func TestScryfallAutocompletesThreeUniqueNamesInLanguage(t *testing.T) {
	fetcher := &fakeFetcher{replies: [][]byte{
		[]byte(`{"data":[{"name":"Sol Ring","printed_name":"Anillo solar"},{"name":"Sol Ring","printed_name":"Anillo solar"},{"name":"Sol Talisman"},{"name":"Solitude"},{"name":"Solar Tide"}]}`),
	}}
	provider := Client{Fetcher: fetcher}

	suggestions, err := provider.Autocomplete(context.Background(), "Sol", "es")

	if err != nil || len(suggestions) != 3 {
		t.Fatalf("Autocomplete() suggestions=%#v err=%v", suggestions, err)
	}
	if suggestions[0] != "Anillo solar" || suggestions[1] != "Sol Talisman" || suggestions[2] != "Solitude" {
		t.Fatalf("suggestions=%#v", suggestions)
	}
	if !strings.Contains(fetcher.targets[0], "lang%3Aes") || !strings.Contains(fetcher.targets[0], "name%3A%2F%5ESol%2F") ||
		!strings.Contains(fetcher.targets[0], "include_multilingual=true") || !strings.Contains(fetcher.targets[0], "order=edhrec") {
		t.Fatalf("target=%q", fetcher.targets[0])
	}
}

func TestScryfallAsksForExactFoilPrinting(t *testing.T) {
	fetcher := &fakeFetcher{replies: [][]byte{
		[]byte(`{"data":[{"name":"Sol Ring","image_uris":{"normal":"https://cards.scryfall.io/c21.jpg"}}]}`),
	}}
	provider := Client{Fetcher: fetcher}

	metadata, err := provider.CardMetadata(context.Background(), model.CardMetadataRequest{Name: "Sol Ring", Edition: "c21", Foil: true})

	if err != nil || metadata.Image == "" {
		t.Fatalf("CardMetadata() metadata=%#v err=%v", metadata, err)
	}
	if !strings.Contains(fetcher.targets[0], "%21%22Sol+Ring%22+set%3Ac21+is%3Afoil") {
		t.Fatalf("target=%q", fetcher.targets[0])
	}
}

func TestScryfallDoesNotAssumeTheFirstVariantInAnEdition(t *testing.T) {
	fetcher := &fakeFetcher{replies: [][]byte{
		[]byte(`{"data":[{"name":"Sol Ring","image_uris":{"normal":"https://cards.scryfall.io/first.jpg"}},{"name":"Sol Ring","image_uris":{"normal":"https://cards.scryfall.io/second.jpg"}}]}`),
		[]byte(`{"name":"Sol Ring","image_uris":{"normal":"https://cards.scryfall.io/card.jpg"}}`),
	}}
	provider := Client{Fetcher: fetcher}

	metadata, err := provider.CardMetadata(context.Background(), model.CardMetadataRequest{Name: "Sol Ring", Edition: "sld"})

	if err != nil || metadata.Image != "https://cards.scryfall.io/card.jpg" {
		t.Fatalf("CardMetadata() metadata=%#v err=%v", metadata, err)
	}
	if len(fetcher.targets) != 2 || !strings.Contains(fetcher.targets[1], "/cards/named") {
		t.Fatalf("targets=%#v", fetcher.targets)
	}
}

func TestScryfallUsesTheFrontFaceImage(t *testing.T) {
	fetcher := &fakeFetcher{replies: [][]byte{
		[]byte(`{"name":"Delver of Secrets","card_faces":[{"image_uris":{"normal":"https://cards.scryfall.io/front.jpg"}},{"image_uris":{"normal":"https://cards.scryfall.io/back.jpg"}}]}`),
	}}
	provider := Client{Fetcher: fetcher}

	metadata, err := provider.CardMetadata(context.Background(), model.CardMetadataRequest{Name: "Delver"})

	if err != nil || metadata.Image != "https://cards.scryfall.io/front.jpg" {
		t.Fatalf("CardMetadata() metadata=%#v err=%v", metadata, err)
	}
}

// Sin Idioma, el Catálogo Contesta en el suyo. Antes Contestaba vacío, que se
// Leía como una Carta que no Existe.
func TestScryfallAutocompleteFallsBackToEnglish(t *testing.T) {
	fetcher := &fakeFetcher{replies: [][]byte{
		[]byte(`{"data":[{"name":"Sol Ring"},{"name":"Sol Talisman"}]}`),
	}}
	provider := Client{Fetcher: fetcher}

	suggestions, err := provider.Autocomplete(context.Background(), "Sol", "")

	if err != nil || len(suggestions) != 2 || suggestions[0] != "Sol Ring" {
		t.Fatalf("Autocomplete() suggestions=%#v err=%v", suggestions, err)
	}
	if !strings.Contains(fetcher.targets[0], "lang%3Aen") || !strings.Contains(fetcher.targets[0], "name%3A%2F%5ESol%2F") {
		t.Fatalf("target=%q", fetcher.targets[0])
	}
}

func TestScryfallAutocompleteEscapesRegexAndHandlesNoMatches(t *testing.T) {
	missing := fetch.StatusError{Code: http.StatusNotFound}
	suggestions, err := Client{Fetcher: failingFetcher{missing}}.Autocomplete(context.Background(), "zzzz", "en")
	if err != nil || len(suggestions) != 0 {
		t.Fatalf("404 autocomplete suggestions=%#v err=%v", suggestions, err)
	}

	down := fetch.StatusError{Code: http.StatusServiceUnavailable}
	provider := Client{Fetcher: failingFetcher{down}}
	if _, err := provider.Autocomplete(context.Background(), "Sol", "en"); !errors.Is(err, down) {
		t.Fatalf("503 err=%v", err)
	}

	fetcher := &fakeFetcher{replies: [][]byte{[]byte(`{"data":[{"name":"Sol (1)/2"}]}`)}}
	_, err = Client{Fetcher: fetcher}.Autocomplete(context.Background(), "Sol (1)/2", "en")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fetcher.targets[0], "name%3A%2F%5ESol+%5C%281%5C%29%5C%2F2%2F") {
		t.Fatalf("escaped target=%q", fetcher.targets[0])
	}
}

func TestScryfallCardMetadataMaps404ToCardNotFound(t *testing.T) {
	missing := fetch.StatusError{Code: http.StatusNotFound}
	for _, req := range []model.CardMetadataRequest{
		{Name: "Sol ("},
		{Name: "Sol (", Language: "es"},
	} {
		_, err := Client{Fetcher: failingFetcher{missing}}.CardMetadata(context.Background(), req)
		if !errors.Is(err, model.ErrCardNotFound) {
			t.Fatalf("CardMetadata(%+v) err=%v, want ErrCardNotFound", req, err)
		}
	}
}

// TestScryfallListsEveryPageOfPrints A card with more than one page of prints must
// be read whole: the Card Kingdom price is only attached when the print is certain,
// and a missing page can make an ambiguous edition look certain.
func TestScryfallListsEveryPageOfPrints(t *testing.T) {
	fetcher := &fakeFetcher{replies: [][]byte{
		[]byte(`{"has_more":true,"data":[{"id":"id-1","set":"C21","collector_number":"1","image_uris":{"normal":"https://cards.scryfall.io/1.jpg"}}]}`),
		[]byte(`{"has_more":false,"data":[{"id":"id-2","set":"C21","collector_number":"2","image_uris":{"normal":"https://cards.scryfall.io/2.jpg"}}]}`),
	}}
	prints, err := Client{Fetcher: fetcher}.CardPrints(context.Background(), "Sol Ring")
	if err != nil || len(prints) != 2 || prints[1].ScryfallID != "id-2" {
		t.Fatalf("CardPrints() prints=%#v err=%v", prints, err)
	}
	if len(fetcher.targets) != 2 || !strings.Contains(fetcher.targets[1], "page=2") {
		t.Fatalf("targets=%q", fetcher.targets)
	}
}

func TestScryfallPrintsFailWhenALaterPageIsMissing(t *testing.T) {
	fetcher := &fakeFetcher{replies: [][]byte{
		[]byte(`{"has_more":true,"data":[{"id":"id-1","set":"C21","collector_number":"1","image_uris":{"normal":"https://cards.scryfall.io/1.jpg"}}]}`),
		[]byte(`not json`),
	}}
	if prints, err := (Client{Fetcher: fetcher}).CardPrints(context.Background(), "Sol Ring"); err == nil {
		t.Fatalf("prints=%#v, want an error: half a list can make a print look certain", prints)
	}
}
