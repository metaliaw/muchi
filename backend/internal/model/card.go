package model

import "errors"

// ErrCardNotFound Says the Catalog Knows no Card by that Name, in that Language
// or in any other. It is an Answer, not a Fault: nobody Needs to Retry it.
var ErrCardNotFound = errors.New("card not found")

type CardMetadataRequest struct {
	Name     string
	Language string
	Edition  string
	Foil     bool
}

type CardMetadata struct {
	Name        string
	PrintedName string
	Edition     string
	Image       string
	URL         string
}

type CardPrint struct {
	Edition         string
	EditionName     string
	CollectorNumber string
	Image           string
	// ScryfallID names this exact print; the Card Kingdom price is looked up by it.
	ScryfallID string
}
