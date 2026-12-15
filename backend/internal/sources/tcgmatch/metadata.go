package tcgmatch

import (
	"context"
	"strings"

	"github.com/cangrejometralleta/muchi-api/internal/model"
)

func (c Client) CardMetadata(ctx context.Context, request model.CardMetadataRequest) (model.CardMetadata, error) {
	base, err := c.validBase(request.Name)
	if err != nil {
		return model.CardMetadata{}, err
	}
	products, err := c.searchCatalog(ctx, base, request.Name, "card")
	if err != nil {
		return model.CardMetadata{}, err
	}
	for _, product := range products {
		if !c.matches(product, request.Language) || request.Edition != "" && !strings.EqualFold(request.Edition, product.SetCode) && !strings.EqualFold(request.Edition, product.SetID) {
			continue
		}
		edition := product.SetCode
		if edition == "" {
			edition = product.SetID
		}
		return model.CardMetadata{Name: product.Name, Edition: edition, Image: product.Image}, nil
	}
	return model.CardMetadata{}, nil
}
