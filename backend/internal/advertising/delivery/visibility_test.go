package delivery

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestVisibleHeartbeatCountsOneRecentProfile(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	id, profile, customer := uuid.NewString(), uuid.NewString(), "customer"
	now := time.Now().UTC()
	s.now = func() time.Time { return now }
	_, err := s.db.Exec(ctx, `INSERT INTO ad_delivery_opportunities(id,cycle_id,profile_id,customer_ref,playback_id,order_id,campaign_id,state,expires_at,authorized_at,display_seconds,asset_url,alt_text,height_fraction) VALUES($1,$2,$3,$4,$5,$6,$7,'AUTHORIZED',$8,$9,10,'/asset','anuncio',0.2)`, id, uuid.NewString(), profile, customer, uuid.NewString(), o.ID, o.CampaignID, now.Add(time.Minute), now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.MarkVisible(ctx, customer, profile, id); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkVisible(ctx, customer, profile, id); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = s.db.QueryRow(ctx, `SELECT count(DISTINCT profile_id) FROM ad_delivery_opportunities WHERE order_id=$1 AND last_visible_at>=$2`, o.ID, now.Add(-15*time.Second)).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("visible profiles=%d", count)
	}
	s.now = func() time.Time { return now.Add(16 * time.Second) }
	d, err := s.Diagnostics(ctx, o.ID)
	if err != nil || d.VisibleNow != 0 {
		t.Fatalf("stale heartbeat still visible: %+v %v", d, err)
	}
	if err = s.MarkVisible(ctx, "other", profile, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("wrong owner: %v", err)
	}
}
