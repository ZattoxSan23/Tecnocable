package postgres

import (
	"os"
	"strings"
	"testing"
)

func TestEnsurePrincipalRetainsMaturityLevel(t *testing.T) {
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	for _, fragment := range []string{
		"SELECT id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level",
		"RETURNING id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level",
		"&profile.MaturityLevel",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("EnsurePrincipal missing maturity contract %q", fragment)
		}
	}
}
