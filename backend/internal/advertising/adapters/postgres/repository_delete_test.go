package postgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"tecnocable-go/backend/internal/advertising/application"
)

func TestDeleteCampaignForeignKeyExplainsLinkedOrders(t *testing.T) {
	err := campaignDeleteError(&pgconn.PgError{Code: "23503", ConstraintName: "ad_orders_campaign_id_fkey"})
	if !errors.Is(err, application.ErrCampaignHasOrders) {
		t.Fatalf("delete error = %v, want linked order conflict", err)
	}
}
