package handler

import (
	"gopkg.in/yaml.v3"
	"os"
	"testing"
)

func TestValidateOpenAPI(t *testing.T) {
	data, err := os.ReadFile("../../openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if document["openapi"] != "3.1.0" {
		t.Fatalf("OpenAPI version = %v", document["openapi"])
	}
}

func TestOpenAPIOfferDocumentsTheCardKingdomPrice(t *testing.T) {
	data, err := os.ReadFile("../../openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Components struct {
			Schemas struct {
				Offer struct {
					Properties map[string]any `yaml:"properties"`
				} `yaml:"Offer"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"ck_usd", "ck_date"} {
		if _, documented := document.Components.Schemas.Offer.Properties[field]; !documented {
			t.Errorf("Offer schema does not document %s", field)
		}
	}
}
