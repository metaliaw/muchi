package handler

import (
	"context"
	"strconv"
	"time"

	"github.com/cangrejometralleta/muchi-api/internal/model"
	"github.com/cangrejometralleta/muchi-api/internal/sources/mtgjson"
)

// defaultCKTimeout bounds the Card Kingdom lookups of one request: the price is a
// reference, so an unanswered store costs the request this wait and nothing more.
const defaultCKTimeout = 2 * time.Second

// CKPreloader is the optional batch step of a CKReader: it warms the prints of a
// page in one round trip before the first lookup.
type CKPreloader interface {
	Preload(ctx context.Context, scryfallIDs []string) error
}

// ckSession is the Card Kingdom lookups of one request. It shares one deadline, warms
// the prints once, and stops asking after the first failure.
type ckSession struct {
	handler Handler
	ctx     context.Context
	cancel  context.CancelFunc
	failed  bool
}

// openCK starts the lookups of one request over the offers it is about to render.
// The caller closes it when the offers are rendered.
func (a Handler) openCK(ctx context.Context, offers []model.Offer) *ckSession {
	timeout := a.CKTimeout
	if timeout <= 0 {
		timeout = defaultCKTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	session := &ckSession{handler: a, ctx: ctx, cancel: cancel}
	if preloader, ok := a.CKPrices.(CKPreloader); ok {
		if ids := ckIDsOf(offers); len(ids) > 0 {
			if err := preloader.Preload(ctx, ids); err != nil {
				session.fail(err)
			}
		}
	}
	return session
}

func (s *ckSession) close() { s.cancel() }

func (s *ckSession) fail(err error) {
	s.failed = true
	if s.handler.Logger != nil {
		s.handler.Logger.Warn("Card Kingdom Price Unavailable", "error", err)
	}
}

// ckIDsOf lists the distinct print ids of the CLP offers that will ask for a price.
func ckIDsOf(offers []model.Offer) []string {
	seen := map[string]bool{}
	var ids []string
	for _, offer := range offers {
		if id := offer.Metadata["scryfall_id"]; id != "" && offer.PriceCurrency == "CLP" && offer.Source != "moxfield" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

// renderOfferWithCK Renders an offer and adds its Card Kingdom price. The price
// is read here, when the offer leaves the API, so the cached offer never freezes it.
func (a Handler) renderOfferWithCK(ctx context.Context, value model.Offer) offerDTO {
	session := a.openCK(ctx, []model.Offer{value})
	defer session.close()
	dto := renderOffer(value)
	dto.CKUSD, dto.CKDate = session.price(value)
	return dto
}

func (a Handler) renderOffersWithCK(ctx context.Context, values []model.Offer) []offerDTO {
	session := a.openCK(ctx, values)
	defer session.close()
	dtos := renderOfferList(values)
	for position, value := range values {
		dtos[position].CKUSD, dtos[position].CKDate = session.price(value)
	}
	return dtos
}

func (a Handler) renderResultWithCK(ctx context.Context, value model.Result) resultDTO {
	var all []model.Offer
	for item := range value.Items {
		all = append(all, value.Items[item].Offers...)
	}
	session := a.openCK(ctx, all)
	defer session.close()
	dto := renderResult(value)
	for item := range value.Items {
		for position, offer := range value.Items[item].Offers {
			dto.Items[item].Offers[position].CKUSD, dto.Items[item].Offers[position].CKDate = session.price(offer)
		}
	}
	return dto
}

// price Answers the Card Kingdom price and its date for a CLP offer, or nothing. A
// Moxfield list already carries the price its own rate was built from, so it is used
// as is; any other offer needs the Scryfall id of its print.
func (s *ckSession) price(offer model.Offer) (string, string) {
	if offer.PriceCurrency != "CLP" {
		return "", ""
	}
	if offer.Source == "moxfield" {
		if price, err := strconv.ParseFloat(offer.Metadata["ck_usd"], 64); err == nil && price > 0 {
			return offer.Metadata["ck_usd"], ""
		}
		return "", ""
	}
	id := offer.Metadata["scryfall_id"]
	if id == "" || s.handler.CKPrices == nil || s.failed {
		return "", ""
	}
	quote, found, err := s.handler.CKPrices.Quote(s.ctx, id, ckFinishKey(offer))
	if err != nil {
		s.fail(err)
		return "", ""
	}
	if !found {
		return "", ""
	}
	return quote.USD, quote.Date
}

// ckFinishKey Reads the finish the way the BFF pill does: the finish field, then the
// variant, then the title, so a store that only writes "Foil" in its title still asks
// for the foil price.
func ckFinishKey(offer model.Offer) string {
	title := offer.Metadata["title"]
	if title == "" {
		title = offer.CardName
	}
	return mtgjson.OfferFinishKey(offer.Finish, offer.Metadata["variant"], title)
}
