package delivery

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type ScheduleHistoryEntry struct {
	At            time.Time       `json:"at"`
	EffectiveAt   *time.Time      `json:"effective_at"`
	Action        string          `json:"action"`
	BeforeHours   int             `json:"before_hours"`
	AfterHours    int             `json:"after_hours"`
	ReleasedParts int             `json:"released_parts"`
	RemovedHours  json.RawMessage `json:"removed_hours"`
}

func (s *Store) ScheduleHistory(ctx context.Context, id string) ([]ScheduleHistoryEntry, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrInvalid
	}
	rows, err := s.db.Query(ctx, `SELECT created_at,(details->>'effective_at')::timestamptz,action,
  coalesce(jsonb_array_length(details->'before'->'allowed_hours'),0),
  coalesce(jsonb_array_length(details->'after'->'allowed_hours'),0),
  coalesce((SELECT sum(coalesce((x->>'released_parts')::integer,(x->>'parts')::integer,0)) FROM jsonb_array_elements(coalesce(details->'removed_hours','[]'::jsonb)) x),0)::integer,
  coalesce(details->'removed_hours','[]'::jsonb)
 FROM ad_commercial_audit WHERE subject_id=$1 AND action IN ('ORDER_REPROGRAM','ORDER_SCHEDULE_RECONCILE') ORDER BY created_at DESC LIMIT 50`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []ScheduleHistoryEntry{}
	for rows.Next() {
		var v ScheduleHistoryEntry
		if err = rows.Scan(&v.At, &v.EffectiveAt, &v.Action, &v.BeforeHours, &v.AfterHours, &v.ReleasedParts, &v.RemovedHours); err != nil {
			return nil, err
		}
		entries = append(entries, v)
	}
	return entries, rows.Err()
}
