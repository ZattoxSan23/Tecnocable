package delivery

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestActivationErrorNamesScheduleInsteadOfCapacity(t *testing.T) {
	err := activationError(Readiness{Blockers: []string{"No existe una ventana futura compatible de reproducción entre la campaña y el pedido"}})
	if !errors.Is(err, ErrScheduleConflict) || strings.Contains(err.Error(), "capacidad o cuota") {
		t.Fatalf("schedule error mislabelled: %v", err)
	}
}

func TestActivationRequiresPublishedCampaignAndReservedHourlyCapacity(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "REACH", 100)
	_, err := s.db.Exec(ctx, `UPDATE ad_campaigns SET published=false WHERE id=$1`, o.CampaignID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveOrder(ctx, o.ID, o, "test"); err == nil {
		t.Fatal("activated an unpublished campaign")
	}
	o.Status = "PAUSED"
	if _, err = s.SaveOrder(ctx, o.ID, o, "test"); err != nil {
		t.Fatal("pausing must remain possible", err)
	}
	_, err = s.db.Exec(ctx, `UPDATE ad_campaigns SET published=true WHERE id=$1`, o.CampaignID)
	if err != nil {
		t.Fatal(err)
	}
	hourly := o
	hourly.ID = ""
	hourly.Status = "DRAFT"
	hourly.Mode = "SHARE"
	hourly.Goal = 0
	hourly, err = s.SaveOrder(ctx, "", hourly, "test")
	if err != nil {
		t.Fatal(err)
	}
	hourly.Status = "ACTIVE"
	if _, err = s.SaveOrder(ctx, hourly.ID, hourly, "test"); err == nil {
		t.Fatal("activated hourly sale with no reservation")
	}
	if err = s.Book(ctx, Booking{OrderID: hourly.ID, From: hourly.StartsAt, To: hourly.StartsAt.Add(time.Hour), Slots: 1}, "test"); err != nil {
		t.Fatal("draft must allow reservation before activation", err)
	}
	if _, err = s.SaveOrder(ctx, hourly.ID, hourly, "test"); err != nil {
		t.Fatal(err)
	}
	report, err := s.Readiness(ctx, hourly)
	if err != nil {
		t.Fatal(err)
	}
	if !report.CanActivate || len(report.Reservations) != 1 || report.Reservations[0].Slots != 1 {
		t.Fatal(report)
	}
	_, err = s.db.Exec(ctx, `UPDATE ad_campaigns SET published=false WHERE id=$1`, o.CampaignID)
	if err != nil {
		t.Fatal(err)
	}
	report, err = s.Readiness(ctx, hourly)
	if err != nil {
		t.Fatal(err)
	}
	if report.CanActivate || !strings.Contains(strings.Join(report.Blockers, " "), "publicada") {
		t.Fatal(report)
	}
}
func TestReadinessIntersectsExplicitHoursWithCampaignWindow(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "IMPRESSIONS", 10)
	s.now = func() time.Time { return o.StartsAt.Add(5 * time.Minute) }
	if _, err := s.db.Exec(ctx, `ALTER TABLE ad_campaigns ADD starts_at timestamptz`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(ctx, `UPDATE ad_campaigns SET starts_at=$2 WHERE id=$1`, o.CampaignID, o.StartsAt.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	o.AllowedHours = []time.Time{o.StartsAt.Add(time.Hour)}
	report, err := s.Readiness(ctx, o)
	if err != nil || report.CanActivate {
		t.Fatalf("accepted nonintersecting schedule %+v %v", report, err)
	}
	if _, err = s.SaveOrder(ctx, o.ID, o, "admin"); err == nil {
		t.Fatal("activated unreachable schedule")
	}
}
func TestReadinessRejectsAnyReservedHourOutsideCampaign(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	o := seedOrder(t, s, "SHARE", 0)
	first := o.StartsAt.Add(time.Hour)
	second := first.Add(time.Hour)
	s.now = func() time.Time { return o.StartsAt }
	if err := s.Book(ctx, Booking{OrderID: o.ID, Hours: []time.Time{first, second}, Slots: 1}, "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(ctx, `ALTER TABLE ad_campaigns ADD ends_at timestamptz`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(ctx, `UPDATE ad_campaigns SET ends_at=$2 WHERE id=$1`, o.CampaignID, second); err != nil {
		t.Fatal(err)
	}
	report, err := s.Readiness(ctx, o)
	if err != nil || report.CanActivate || len(report.Reservations) != 2 || !report.Reservations[0].Compatible || report.Reservations[1].Compatible {
		t.Fatalf("mixed hours accepted %+v %v", report, err)
	}
	o.Status = "ACTIVE"
	if _, err = s.SaveOrder(ctx, o.ID, o, "admin"); err == nil {
		t.Fatal("activated impossible reserved hour")
	}
}
