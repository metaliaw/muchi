package search

import (
	"strings"
	"unicode/utf8"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

const maxCardNameBytes = 200

// ValidateCreate Bounds one Search Request by the configured Card and Quantity Limits.
func ValidateCreate(input model.CreateInput, maxCards, maxQuantity int) error {
	if !validGame(input.Game) || len(input.Cards) == 0 || len(input.Cards) > maxCards {
		return ErrInvalid
	}
	if _, err := model.ReadMatchMode(string(input.Options.Match)); err != nil {
		return ErrInvalid
	}
	if _, err := model.ReadProductKind(string(input.Options.Kind)); err != nil {
		return ErrInvalid
	}
	for _, card := range input.Cards {
		if _, err := readCardName(card.Name, ErrInvalid); err != nil || card.Quantity < 1 || card.Quantity > maxQuantity {
			return ErrInvalid
		}
	}
	return nil
}

// readCardName Trims a Caller-Supplied Card Name and Refuses Empty, Oversized,
// Control-Byte, or Injection-Like Payloads before touching external Catalogs.
func readCardName(raw string, missingErr error) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", missingErr
	}
	if !utf8.ValidString(name) || len(name) > maxCardNameBytes || unsafeCardSyntax(name) {
		return "", ErrInvalid
	}
	return name, nil
}

func unsafeCardSyntax(name string) bool {
	if strings.ContainsAny(name, "<>;`\\") || strings.Contains(name, "--") || strings.Contains(name, "/*") || strings.Contains(name, "*/") {
		return true
	}
	if strings.Contains(name, "=") && strings.ContainsAny(name, "'\"") {
		return true
	}
	for _, ch := range name {
		if ch < 0x20 || ch == 0x7f {
			return true
		}
	}
	return false
}

func validGame(game model.Game) bool {
	return game == model.GameMagic || game == model.GamePokemon || game == model.GameYuGiOh ||
		game == model.GameOnePiece || game == model.GameDigimon || game == model.GameRiftbound ||
		game == model.GameMitos
}
