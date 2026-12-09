package api

import (
	"os"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestAdultPINOpenAPIContract(t *testing.T) {
	data, err := os.ReadFile("openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths      map[string]any `yaml:"paths"`
		Components struct {
			Schemas    map[string]any `yaml:"schemas"`
			Parameters map[string]any `yaml:"parameters"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"/parental/pin", "/parental/pin/generate", "/parental/grants"} {
		if _, ok := doc.Paths[route]; !ok {
			t.Errorf("missing %s", route)
		}
	}
	for _, schema := range []string{"Profile", "SetParentalPinRequest", "GenerateAdultPinRequest", "CreateParentalGrantRequest"} {
		if _, ok := doc.Components.Schemas[schema]; !ok {
			t.Errorf("missing %s", schema)
		}
	}
	if _, ok := doc.Components.Parameters["ProfileUnlock"]; !ok {
		t.Error("missing X-Profile-Unlock parameter")
	}
}
