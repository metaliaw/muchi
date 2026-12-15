package model

import "errors"

// ErrNoList Answers a Refresh that Named a Store or a Label nobody Publishes.
var ErrNoList = errors.New("no store list matches")

// GameSupport Says what a Game can be Asked for: Cards, Boxes, or both.
type GameSupport struct {
	Key       string
	Name      string
	Singles   bool
	Sealed    bool
	Languages []Language
}

// Language Is a Code with what a Box needs to Draw it.
type Language struct {
	Code    string
	Label   string
	Example string
}

// Asked Answers whether this Game can be Asked for that Kind at all.
func (g GameSupport) Asked(sealed bool) bool {
	if sealed {
		return g.Sealed
	}
	return g.Singles
}

// ListedLocation Is where a Store Stands, as far as its Configuration Knows.
type ListedLocation struct {
	Country   string
	Region    string
	City      string
	District  string
	Pickup    string
	Street    string
	Latitude  *float64
	Longitude *float64
}

// ListedStore Is one Store a Caller can Name, with the Games it Answers for.
type ListedStore struct {
	ID        string
	Name      string
	Platform  string
	Games     []string
	Locations []ListedLocation
}
