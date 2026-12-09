package postgres

import (
	"os"
	"strings"
	"testing"
)

func TestCampaignTargetsMigrationAllowsGlobalTargets(t *testing.T) {
	sql, err := os.ReadFile("../../../../migrations/000028_ad_campaign_targets_nullable_identity.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sql), "UNIQUE NULLS NOT DISTINCT") {
		t.Fatal("campaign targets must allow a GLOBAL target with null target_id and section")
	}
	nullable, err := os.ReadFile("../../../../migrations/000029_ad_campaign_targets_drop_not_null.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(nullable), "ALTER COLUMN target_id DROP NOT NULL") || !strings.Contains(string(nullable), "ALTER COLUMN section DROP NOT NULL") {
		t.Fatal("campaign targets must make target_id and section nullable for GLOBAL targets")
	}
}
