package mtgjson

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

const identifiersCSV = `uuid,scryfallId,name
uuid-a,sf-sol-ring,Sol Ring
uuid-b,sf-sol-ring,Sol Ring
uuid-c,sf-mana-crypt,Mana Crypt
uuid-d,,No Scryfall
uuid-e,sf-no-ck,No CK
`

func pricesJSON(data string) string {
	return `{"meta":{"date":"2026-12-23","version":"5.3.0"},"data":{` + data + `}}`
}

func cardKingdom(retail string) string {
	return `{"paper":{"tcgplayer":{"retail":{"normal":{"2026-12-23":99.0}}},"cardkingdom":{"buylist":{},"retail":` + retail + `,"currency":"USD"}}}`
}

func TestBuildCKTableJoinsUUIDToScryfallID(t *testing.T) {
	prices := pricesJSON(`"uuid-c":` + cardKingdom(`{"normal":{"2026-12-23":3.99},"foil":{"2026-12-23":18.99}}`))
	table, date, err := BuildCKTable(strings.NewReader(prices), strings.NewReader(identifiersCSV))
	if err != nil {
		t.Fatal(err)
	}
	want := model.CKPrices{Normal: 399, Foil: 1899}
	if got := table["sf-mana-crypt"]; got != want {
		t.Fatalf("sf-mana-crypt = %+v, want %+v", got, want)
	}
	if date != "2026-12-23" {
		t.Fatalf("date = %q, want 2026-12-23", date)
	}
}

func TestBuildCKTableMergesUUIDsOfOnePrint(t *testing.T) {
	prices := pricesJSON(
		`"uuid-a":` + cardKingdom(`{"normal":{"2026-12-23":1.5}}`) + `,` +
			`"uuid-b":` + cardKingdom(`{"foil":{"2026-12-23":4.25},"etched":{"2026-12-23":9.0}}`))
	table, _, err := BuildCKTable(strings.NewReader(prices), strings.NewReader(identifiersCSV))
	if err != nil {
		t.Fatal(err)
	}
	want := model.CKPrices{Normal: 150, Foil: 425, Etched: 900}
	if got := table["sf-sol-ring"]; got != want {
		t.Fatalf("sf-sol-ring = %+v, want %+v", got, want)
	}
}

func TestBuildCKTableSkipsUUIDWithoutCKOrWithoutScryfallID(t *testing.T) {
	prices := pricesJSON(
		`"uuid-d":` + cardKingdom(`{"normal":{"2026-12-23":2.0}}`) + `,` +
			`"uuid-e":{"paper":{"tcgplayer":{"retail":{"normal":{"2026-12-23":5.0}}}}},` +
			`"uuid-unknown":` + cardKingdom(`{"normal":{"2026-12-23":2.0}}`))
	table, _, err := BuildCKTable(strings.NewReader(prices), strings.NewReader(identifiersCSV))
	if err != nil {
		t.Fatal(err)
	}
	if len(table) != 0 {
		t.Fatalf("table = %+v, want empty", table)
	}
}

func TestBuildCKTableUsesLatestDateOfEachFinish(t *testing.T) {
	prices := pricesJSON(`"uuid-c":` + cardKingdom(`{"normal":{"2026-12-21":1.0,"2026-12-23":3.0,"2026-12-22":2.0}}`))
	table, _, err := BuildCKTable(strings.NewReader(prices), strings.NewReader(identifiersCSV))
	if err != nil {
		t.Fatal(err)
	}
	if got := table["sf-mana-crypt"].Normal; got != 300 {
		t.Fatalf("normal = %d, want 300", got)
	}
}

func TestBuildCKTableAcceptsMetaAfterData(t *testing.T) {
	prices := `{"data":{"uuid-c":` + cardKingdom(`{"normal":{"2026-12-23":3.99}}`) + `},"meta":{"date":"2026-12-23"}}`
	table, date, err := BuildCKTable(strings.NewReader(prices), strings.NewReader(identifiersCSV))
	if err != nil || date != "2026-12-23" || table["sf-mana-crypt"].Normal != 399 {
		t.Fatalf("table = %+v, date = %q, err = %v", table, date, err)
	}
}

func TestBuildCKTableRejectsMalformedInput(t *testing.T) {
	if _, _, err := BuildCKTable(strings.NewReader(`{"data":`), strings.NewReader(identifiersCSV)); err == nil {
		t.Fatal("truncated prices must fail")
	}
	if _, _, err := BuildCKTable(strings.NewReader(pricesJSON("")), strings.NewReader("name,other\nx,y\n")); err == nil {
		t.Fatal("identifiers without uuid and scryfallId columns must fail")
	}
}

func gzipped(t *testing.T, text string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	if _, err := writer.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestFetchCKTableGunzipsBothFiles(t *testing.T) {
	prices := gzipped(t, pricesJSON(`"uuid-c":`+cardKingdom(`{"normal":{"2026-12-23":3.99}}`)))
	identifiers := gzipped(t, identifiersCSV)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request must carry a User-Agent")
		}
		switch r.URL.Path {
		case "/prices.json.gz":
			w.Write(prices)
		case "/ids.csv.gz":
			w.Write(identifiers)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := Client{HTTP: server.Client(), PricesURL: server.URL + "/prices.json.gz", IdentifiersURL: server.URL + "/ids.csv.gz"}
	table, date, err := client.FetchCKTable(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if table["sf-mana-crypt"].Normal != 399 || date != "2026-12-23" {
		t.Fatalf("table = %+v, date = %q", table, date)
	}
}

func TestFetchCKTableRejectsNon200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "challenge", http.StatusForbidden)
	}))
	defer server.Close()
	client := Client{HTTP: server.Client(), PricesURL: server.URL + "/p", IdentifiersURL: server.URL + "/i"}
	if _, _, err := client.FetchCKTable(context.Background()); err == nil {
		t.Fatal("a 403 must be an error")
	}
}

func TestFinishKey(t *testing.T) {
	cases := map[string]string{
		"Foil": "foil", "foil": "foil", "Etched Foil": "etched", "etched": "etched",
		"nonfoil": "normal", "Non-Foil": "normal", "": "normal", "Normal": "normal",
		// What real stores write: Magic4Ever's option is literally "No Foil".
		"No Foil": "normal", "NO FOIL": "normal", "Sin Foil": "normal", "Sin foil": "normal",
	}
	for finish, want := range cases {
		if got := FinishKey(finish); got != want {
			t.Errorf("FinishKey(%q) = %q, want %q", finish, got, want)
		}
	}
}

// TestOfferFinishKeyReadsTheFieldThenTheVariantThenTheTitle Mirrors the order the
// pill beside the price is built in (bff/muchi/mtg/treatment.py), so the price
// compared and the finish shown never disagree.
func TestOfferFinishKeyReadsTheFieldThenTheVariantThenTheTitle(t *testing.T) {
	cases := []struct{ name, finish, variant, title, want string }{
		{"field names it", "Foil", "", "", "foil"},
		{"variant names it", "", "Foil NM Inglés", "Sol Ring", "foil"},
		{"title names it", "", "", "Sol Ring [C21] Foil", "foil"},
		{"title names etched", "", "", "Sol Ring Etched Foil", "etched"},
		{"the field wins over the title", "No Foil", "", "Sol Ring Foil", "normal"},
		{"the variant wins over the title", "", "Sin Foil", "Sol Ring Foil", "normal"},
		{"accents are ignored", "", "Sin Fóil", "", "normal"},
		{"nothing says foil", "", "NM Inglés", "Sol Ring [C21] #263", "normal"},
		{"a store that writes Normal", "", "", "Sol Ring [ZNC Normal Inglés NM Normal]", "normal"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := OfferFinishKey(test.finish, test.variant, test.title); got != test.want {
				t.Fatalf("OfferFinishKey(%q, %q, %q) = %q, want %q", test.finish, test.variant, test.title, got, test.want)
			}
		})
	}
}
