package model

import "time"

// CKPrices holds the Card Kingdom retail prices of one print, in USD cents.
// Zero means Card Kingdom has no price for that finish.
type CKPrices struct {
	Normal, Foil, Etched int
}

// CKQuote is the Card Kingdom price shown next to an offer.
// USD is a decimal such as "3.99"; Date is the day of the data, such as "2026-12-23".
type CKQuote struct {
	USD  string
	Date string
}

// CKShard holds the prices of every print whose Scryfall id starts with one
// two-character prefix, so a lookup reads one small document.
type CKShard struct {
	Date   string
	Prices map[string]CKPrices
}

// CKMeta describes the snapshot the shards hold. It is written after them.
type CKMeta struct {
	Date        string
	Count       int
	RefreshedAt time.Time
}
