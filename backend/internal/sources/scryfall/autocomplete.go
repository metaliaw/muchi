package scryfall

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

const autocompleteLimit = 3

func (c Client) Autocomplete(ctx context.Context, text, language string) ([]string, error) {
	if text == "" {
		return []string{}, nil
	}
	// Sin Idioma no hay Consulta que Hacer, y Contestar vacío Parecía que la
	// Carta no Existe. El Catálogo Está escrito en Inglés: ese es el Idioma de
	// quien no Pidió otro.
	if language == "" {
		language = defaultLanguage
	}
	body, err := c.fetch(ctx, "/cards/search", url.Values{
		"q":                    {fmt.Sprintf(`lang:%s name:/^%s/`, language, escapeRegex(text))},
		"include_multilingual": {"true"},
		"unique":               {"cards"},
		"order":                {"edhrec"},
	})
	if err != nil {
		if isStatusNotFound(err) {
			return []string{}, nil
		}
		return nil, err
	}
	var result cardList
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	names := make([]string, 0, autocompleteLimit)
	seen := map[string]bool{}
	for _, card := range result.Data {
		name := card.PrintedName
		if name == "" {
			name = card.Name
		}
		if name != "" && !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
		if len(names) == autocompleteLimit {
			break
		}
	}
	return names, nil
}

func escapeRegex(text string) string {
	return strings.ReplaceAll(regexp.QuoteMeta(text), "/", `\/`)
}

func (c Client) firstCard(ctx context.Context, path string, query url.Values) (*scryfallCard, error) {
	body, err := c.fetch(ctx, path, query)
	if err != nil {
		return nil, err
	}
	if path == "/cards/search" {
		var result cardList
		if err := json.Unmarshal(body, &result); err != nil || len(result.Data) == 0 {
			return nil, err
		}
		return &result.Data[0], nil
	}
	var card scryfallCard
	if err := json.Unmarshal(body, &card); err != nil {
		return nil, err
	}
	return &card, nil
}
