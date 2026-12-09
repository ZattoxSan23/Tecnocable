package postgres

import (
	"os"
	"strings"
	"testing"
)

func TestMutationSQLUsesCustomerScopedAdvisoryTransactions(t *testing.T) {
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	for _, fragment := range []string{
		"is_principal, maturity_level, EXISTS(SELECT 1 FROM profile_pins",
		"Begin(ctx)",
		"pg_advisory_xact_lock(hashtext($1))",
		"COUNT(*) FROM profiles WHERE customer_ref=$1",
		"is_principal, maturity_level) VALUES ($1, $2, $3, $4, $5, $6)",
		"count == 0",
		"INSERT INTO profiles",
		"WHERE id=$1 AND customer_ref=$2",
		"parental_pins",
		"ON CONFLICT (customer_ref) DO UPDATE",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("repository missing SQL contract %q", fragment)
		}
	}
}

func TestProfileReadsUsePINExistenceAndDeleteRemovesOnlyOwnedHash(t *testing.T) {
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	if strings.Count(text, "EXISTS(SELECT 1 FROM profile_pins") < 2 {
		t.Fatal("ListOwned and GetOwned must read PIN existence")
	}
	if !strings.Contains(text, "DELETE FROM profile_pins WHERE profile_id=$1") {
		t.Fatal("missing PIN deletion")
	}
	if !strings.Contains(text, "RETURNING id::text, customer_ref, name, profile_type, avatar_key, is_principal, maturity_level, EXISTS(SELECT 1 FROM profile_pins") {
		t.Fatal("UpdateOwned must return current PIN indicator")
	}
}

func TestPrincipalAdultPINWritesKeepLegacyRollbackHashWithoutCopyingSecondaries(t *testing.T) {
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	if !strings.Contains(text, "INSERT INTO parental_pins(customer_ref,pin_hash)") ||
		!strings.Contains(text, "WHERE p.id=$1 AND p.is_principal AND p.profile_type='ADULT'") {
		t.Fatal("principal adult PIN writes must mirror only to the legacy principal hash")
	}
}

func TestSettingsAndTemplateSQLFailClosedAndKeepPINHashesPrivate(t *testing.T) {
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	for _, fragment := range []string{
		"func (repository Repository) GetSettings",
		"INSERT INTO parental_settings(customer_ref) VALUES ($1)",
		"ON CONFLICT (customer_ref) DO NOTHING",
		"EXISTS(SELECT 1 FROM adult_profile_pins ap JOIN profiles p ON p.id=ap.profile_id WHERE p.customer_ref=s.customer_ref AND p.profile_type='ADULT')",
		"func (repository Repository) UpdateSettings",
		"UPDATE parental_settings SET adult_content_enabled=$2, lock_adult_profile=$3, updated_at=now() WHERE customer_ref=$1",
		"func (repository Repository) ListEnabledTemplates",
		"FROM profile_templates WHERE enabled=true ORDER BY display_order, name",
		"func (repository Repository) GetEnabled",
		"FROM profile_templates WHERE id=$1 AND enabled=true",
		"func (repository Repository) ListTemplates",
		"FROM profile_templates ORDER BY display_order, name",
		"func (repository Repository) SaveTemplate",
		"INSERT INTO profile_templates",
		"func (repository Repository) UpdateTemplate",
		"UPDATE profile_templates SET slug=$2, name=$3, profile_type=$4, maturity_level=$5, avatar_key=$6, display_order=$7, enabled=$8, updated_at=now() WHERE id=$1",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("repository missing SQL contract %q", fragment)
		}
	}
	if strings.Contains(text, "SELECT s.customer_ref, p.pin_hash") {
		t.Fatal("settings query selects a parental PIN hash")
	}
}

func TestParentalSettingsMigrationDefaultsToClosedAdultAccess(t *testing.T) {
	source, err := os.ReadFile("../../../../migrations/000022_parental_settings_and_profile_templates.sql")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	for _, fragment := range []string{
		"CREATE TABLE parental_settings",
		"adult_content_enabled BOOLEAN NOT NULL DEFAULT FALSE",
		"lock_adult_profile BOOLEAN NOT NULL DEFAULT TRUE",
		"CREATE TABLE profile_templates",
		"CHECK (profile_type = 'ADULT' OR maturity_level < 18)",
		"('adultos','Adultos',TRUE,9990,FALSE)",
		"ON CONFLICT (slug) DO UPDATE SET is_adult=TRUE, updated_at=now()",
		"DROP TABLE IF EXISTS profile_templates",
		"DROP TABLE IF EXISTS parental_settings",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("migration missing contract %q", fragment)
		}
	}
}
