// Package mtgjson reads Card Kingdom prices as MTGJSON republishes them every day.
//
// Card Kingdom's own price list answers automated clients with a Cloudflare
// challenge, so it is never read directly. MTGJSON publishes the same retail
// prices openly, keyed by its own uuid, plus a table that joins each uuid to a
// Scryfall id.
package mtgjson

import (
	"compress/gzip"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

const (
	// PricesURL holds today's prices of every uuid, gzipped JSON.
	PricesURL = "https://mtgjson.com/api/v5/AllPricesToday.json.gz"
	// IdentifiersURL joins each uuid to its Scryfall id, gzipped CSV.
	IdentifiersURL = "https://mtgjson.com/api/v5/csv/cardIdentifiers.csv.gz"

	userAgent = "muchi-api"
)

// Client downloads the two MTGJSON files. The URLs are fields so tests can point elsewhere.
type Client struct {
	HTTP                      *http.Client
	PricesURL, IdentifiersURL string
}

// FetchCKTable downloads both files, gunzips them while streaming, and joins them.
func (c Client) FetchCKTable(ctx context.Context) (map[string]model.CKPrices, string, error) {
	identifiers, err := c.open(ctx, c.IdentifiersURL)
	if err != nil {
		return nil, "", err
	}
	defer identifiers.Close()
	prices, err := c.open(ctx, c.PricesURL)
	if err != nil {
		return nil, "", err
	}
	defer prices.Close()
	return BuildCKTable(prices, identifiers)
}

type gunzipped struct {
	*gzip.Reader
	body io.Closer
}

func (g gunzipped) Close() error { return errors.Join(g.Reader.Close(), g.body.Close()) }

func (c Client) open(ctx context.Context, url string) (io.ReadCloser, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("download %s: status %d", url, response.StatusCode)
	}
	reader, err := gzip.NewReader(response.Body)
	if err != nil {
		response.Body.Close()
		return nil, fmt.Errorf("gunzip %s: %w", url, err)
	}
	return gunzipped{Reader: reader, body: response.Body}, nil
}

// priceEntry keeps only what is read from one uuid: its Card Kingdom retail prices.
type priceEntry struct {
	Paper struct {
		CardKingdom struct {
			// Retail maps a finish to its prices by date.
			Retail map[string]map[string]float64 `json:"retail"`
		} `json:"cardkingdom"`
	} `json:"paper"`
}

// BuildCKTable joins the prices to the identifiers and answers Scryfall id to
// Card Kingdom prices, plus the date of the data. Both inputs are decompressed
// streams. The prices file is never held whole: it is decoded one uuid at a time.
//
// Several uuids can name one print (a foil version is its own uuid), so their
// prices merge; the first non-zero price of a finish wins.
//
// Checked against the real files on 2026-12-23: 94,347 prints with a price, of
// which 47,951 carry both a normal and a foil price under one Scryfall id, and
// 1,025 an etched price.
func BuildCKTable(prices io.Reader, identifiers io.Reader) (map[string]model.CKPrices, string, error) {
	scryfallOf, err := readIdentifiers(identifiers)
	if err != nil {
		return nil, "", err
	}
	table := make(map[string]model.CKPrices)
	date, err := readPrices(prices, func(uuid string, entry priceEntry) {
		id := scryfallOf[uuid]
		if id == "" {
			return
		}
		found := readFinishes(entry)
		if found == (model.CKPrices{}) {
			return
		}
		table[id] = mergePrices(table[id], found)
	})
	if err != nil {
		return nil, "", err
	}
	return table, date, nil
}

func readIdentifiers(source io.Reader) (map[string]string, error) {
	reader := csv.NewReader(source)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read identifiers header: %w", err)
	}
	uuidColumn, scryfallColumn := -1, -1
	for position, name := range header {
		switch name {
		case "uuid":
			uuidColumn = position
		case "scryfallId":
			scryfallColumn = position
		}
	}
	if uuidColumn < 0 || scryfallColumn < 0 {
		return nil, errors.New("identifiers need uuid and scryfallId columns")
	}
	scryfallOf := make(map[string]string)
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return scryfallOf, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read identifiers: %w", err)
		}
		if len(row) <= max(uuidColumn, scryfallColumn) || row[scryfallColumn] == "" {
			continue
		}
		scryfallOf[row[uuidColumn]] = row[scryfallColumn]
	}
}

// readPrices walks the top-level object in whatever order its keys come.
func readPrices(source io.Reader, visit func(uuid string, entry priceEntry)) (string, error) {
	decoder := json.NewDecoder(source)
	if err := expectDelimiter(decoder, '{'); err != nil {
		return "", err
	}
	date := ""
	for decoder.More() {
		key, err := readKey(decoder)
		if err != nil {
			return "", err
		}
		switch key {
		case "meta":
			var meta struct {
				Date string `json:"date"`
			}
			if err := decoder.Decode(&meta); err != nil {
				return "", fmt.Errorf("read prices meta: %w", err)
			}
			date = meta.Date
		case "data":
			if err := expectDelimiter(decoder, '{'); err != nil {
				return "", err
			}
			for decoder.More() {
				uuid, err := readKey(decoder)
				if err != nil {
					return "", err
				}
				var entry priceEntry
				if err := decoder.Decode(&entry); err != nil {
					return "", fmt.Errorf("read prices of %s: %w", uuid, err)
				}
				visit(uuid, entry)
			}
			if err := expectDelimiter(decoder, '}'); err != nil {
				return "", err
			}
		default:
			var skipped json.RawMessage
			if err := decoder.Decode(&skipped); err != nil {
				return "", fmt.Errorf("skip %s: %w", key, err)
			}
		}
	}
	if err := expectDelimiter(decoder, '}'); err != nil {
		return "", err
	}
	if date == "" {
		return "", errors.New("prices carry no date")
	}
	return date, nil
}

func expectDelimiter(decoder *json.Decoder, want json.Delim) error {
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("read prices: %w", err)
	}
	if delimiter, ok := token.(json.Delim); !ok || delimiter != want {
		return fmt.Errorf("read prices: expected %q, found %v", want, token)
	}
	return nil
}

func readKey(decoder *json.Decoder) (string, error) {
	token, err := decoder.Token()
	if err != nil {
		return "", fmt.Errorf("read prices: %w", err)
	}
	key, ok := token.(string)
	if !ok {
		return "", fmt.Errorf("read prices: expected a key, found %v", token)
	}
	return key, nil
}

func readFinishes(entry priceEntry) model.CKPrices {
	retail := entry.Paper.CardKingdom.Retail
	return model.CKPrices{
		Normal: latestCents(retail["normal"]),
		Foil:   latestCents(retail["foil"]),
		Etched: latestCents(retail["etched"]),
	}
}

// latestCents takes the price of the latest date key; ISO dates sort as text.
func latestCents(byDate map[string]float64) int {
	latest := ""
	for date := range byDate {
		if date > latest {
			latest = date
		}
	}
	if latest == "" || byDate[latest] <= 0 {
		return 0
	}
	return int(math.Round(byDate[latest] * 100))
}

func mergePrices(kept, found model.CKPrices) model.CKPrices {
	if kept.Normal == 0 {
		kept.Normal = found.Normal
	}
	if kept.Foil == 0 {
		kept.Foil = found.Foil
	}
	if kept.Etched == 0 {
		kept.Etched = found.Etched
	}
	return kept
}

// finishPhrases lists what stores write for each finish, in the order the BFF
// reads them (bff/muchi/mtg/treatment.py FINISHES): the first match wins, so
// "no foil" is settled before "foil". Phrases are matched inside the text, after
// lowercasing and dropping accents.
var finishPhrases = []struct {
	key     string
	phrases []string
}{
	{"etched", []string{"etched"}},
	{"normal", []string{"no foil", "nonfoil", "non foil", "non-foil", "non_foil", "sin foil", "normal"}},
	{"foil", []string{"foil"}},
}

// readFinish answers the finish a text names, or "" when it names none.
func readFinish(text string) string {
	flat := foldAccents(strings.ToLower(text))
	for _, finish := range finishPhrases {
		for _, phrase := range finish.phrases {
			if strings.Contains(flat, phrase) {
				return finish.key
			}
		}
	}
	return ""
}

func foldAccents(text string) string {
	return strings.Map(func(letter rune) rune {
		if letter >= '\u0300' && letter <= '\u036f' {
			return -1
		}
		return letter
	}, norm.NFKD.String(text))
}

// OfferFinishKey names the price column an offer reads: "foil", "etched" or
// "normal". Stores write the finish in their option field, in their variant or
// only in the title, so it reads the field, then the variant, then the title,
// like the treatment pill beside the price. The price compared and the finish
// shown then never disagree. Text that names no finish means a normal copy.
func OfferFinishKey(finish, variant, title string) string {
	for _, text := range []string{finish, variant, title} {
		if key := readFinish(text); key != "" {
			return key
		}
	}
	return "normal"
}

// FinishKey names the price column for a finish field alone.
func FinishKey(finish string) string { return OfferFinishKey(finish, "", "") }
