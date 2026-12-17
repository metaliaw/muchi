package search

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

func FuzzValidateCreateAndCardName(f *testing.F) {
	seeds := []string{
		"Sol Ring",
		"Fire // Ice",
		"Urza's Saga",
		"'Ach! Hans, Run!'",
		"Pokémon 🔥 Ñandú",
		"Sol (",
		"",
		"   ",
		"<script>alert(1)</script>",
		"<img src=x onerror=alert(1)>",
		"' OR '1'='1",
		"Sol; DROP TABLE cards--",
		"Sol\x00Ring",
		strings.Repeat("x", 250),
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		name, err := readCardName(raw, ErrNoCardName)
		if err == nil {
			if name == "" || !utf8.ValidString(name) || len(name) > maxCardNameBytes || unsafeCardSyntax(name) {
				t.Fatalf("readCardName(%q) accepted unsafe value %q", raw, name)
			}
		}

		input := model.CreateInput{
			Game:    model.GameMagic,
			Cards:   []model.CardInput{{Name: raw, Quantity: 1}},
			Options: model.Options{VerifyStock: false, Match: model.MatchExact, Kind: model.KindSingle},
		}
		if vErr := ValidateCreate(input, 500, 99); (err == nil) != (vErr == nil) {
			t.Fatalf("ValidateCreate(%q) err=%v diverged from readCardName err=%v", raw, vErr, err)
		}
	})
}
