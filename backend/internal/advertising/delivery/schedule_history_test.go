package delivery

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestScheduleHistoryListsReprogrammedHours(t *testing.T) {
	s := testStore(t)
	o := seedOrder(t, s, "SHARE", 0)
	pauseOrderForEdit(t, s, &o)
	first := s.now().UTC().Truncate(time.Hour).Add(2 * time.Hour)
	o.StartsAt, o.EndsAt = first, first.Add(3*time.Hour)
	o.AllowedHours = []time.Time{first}
	var err error
	o, err = s.SaveOrder(context.Background(), o.ID, o, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Book(context.Background(), Booking{OrderID: o.ID, Hours: o.AllowedHours, Slots: 2}, "test"); err != nil {
		t.Fatal(err)
	}
	o.AllowedHours = []time.Time{first.Add(time.Hour)}
	_, err = s.ReprogramOrder(context.Background(), o.ID, ScheduleChange{Order: o, Preserve: true, AutoTransfer: true, RequestID: uuid.NewString()}, "test")
	if err != nil {
		t.Fatal(err)
	}
	history, err := s.ScheduleHistory(context.Background(), o.ID)
	if err != nil || len(history) == 0 || history[0].ReleasedParts != 2 {
		t.Fatalf("history %+v %v", history, err)
	}
}
