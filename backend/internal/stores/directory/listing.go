package directory

import (
	"sort"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

// ListedStores Reduces the Enabled Stores to what a Map or a Picker Needs.
func ListedStores(config Config) []model.ListedStore {
	listed := make([]model.ListedStore, 0, len(config.Stores))
	for domain, store := range config.Stores {
		if !store.Enabled {
			continue
		}
		locations := make([]model.ListedLocation, 0, len(store.Locations))
		for _, location := range store.Locations {
			locations = append(locations, model.ListedLocation(location))
		}
		listed = append(listed, model.ListedStore{
			ID:        domain,
			Name:      store.Name,
			Platform:  store.Platform,
			Games:     append([]string{}, store.Games...),
			Locations: locations,
		})
	}
	sort.Slice(listed, func(one, other int) bool { return listed[one].ID < listed[other].ID })
	return listed
}
