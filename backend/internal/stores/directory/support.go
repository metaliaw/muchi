package directory

import (
	"slices"
	"sort"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

// SupportedGames Reduces every Enabled Game to what its Sources Sell.
//
// A Game whose Sources Sell nothing Stays out: Offering it would Promise a
// Search that Answers empty however it is Asked.
func SupportedGames(config Config) []model.GameSupport {
	supported := make([]model.GameSupport, 0, len(config.Games))
	for key, game := range config.Games {
		if !game.Enabled {
			continue
		}
		found := model.GameSupport{Key: key, Name: game.Name, Languages: languagesOf(config, game)}
		for _, provider := range config.SearchProviders {
			if !provider.Enabled || !slices.Contains(provider.Games, key) {
				continue
			}
			found.Singles = found.Singles || provider.ServesSingles()
			found.Sealed = found.Sealed || provider.ServesSealed()
		}
		for _, store := range config.Stores {
			if !storeAnswers(store, game, key) {
				continue
			}
			found.Singles = found.Singles || store.SellsSingles()
			found.Sealed = found.Sealed || store.SellsSealed()
		}
		if found.Singles || found.Sealed {
			supported = append(supported, found)
		}
	}
	// El Orden es del Nombre, no del Mapa: una Lista que Cambia de Orden entre
	// dos Llamadas Mueve el Selector debajo de quien lo Está mirando.
	sort.Slice(supported, func(one, other int) bool {
		return supported[one].Name < supported[other].Name
	})
	return supported
}

// storeAnswers Repeats the Rule that Builds the Sources, so what the Selector
// Offers and what the Search Asks cannot Drift apart.
func storeAnswers(store StoreConfig, game GameConfig, key string) bool {
	if !store.Enabled || !store.IsSearched() || !slices.Contains(store.Games, key) {
		return false
	}
	if len(store.Lists) > 0 && slices.Contains(game.Origins, "moxfield") {
		return true
	}
	return slices.Contains(game.Origins, store.Platform)
}

// languagesOf Reads a Game's Declared Languages against the Catalog. Validation
// Already Refused a Code the Catalog does not Know.
func languagesOf(config Config, game GameConfig) []model.Language {
	var languages []model.Language
	for _, code := range game.Languages.Supported {
		entry := config.Languages[code]
		languages = append(languages, model.Language{Code: code, Label: entry.Label, Example: entry.Example})
	}
	return languages
}

// SupportedLanguages Maps each Game that Declares Languages to their Codes.
// A Game Missing from the Map Declared none, and a Caller may Name any.
func SupportedLanguages(config Config) map[string][]string {
	supported := map[string][]string{}
	for key, game := range config.Games {
		if game.Enabled && game.Languages.Declared() {
			supported[key] = append([]string{}, game.Languages.Supported...)
		}
	}
	return supported
}
