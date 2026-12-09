package trailer

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"slices"
	"time"
)

type Event struct {
	SessionID   string `json:"session_id"`
	ContentType string `json:"content_type"`
	ContentID   string `json:"content_id"`
	Kind        string `json:"kind"`
	ErrorCode   string `json:"error_code,omitempty"`
}

func (e Event) Valid() bool {
	_, sid := uuid.Parse(e.SessionID)
	_, cid := uuid.Parse(e.ContentID)
	if sid != nil || cid != nil || (e.ContentType != "MOVIE" && e.ContentType != "SERIES") || !slices.Contains([]string{"OPEN", "START", "END", "ERROR"}, e.Kind) {
		return false
	}
	if e.Kind != "ERROR" {
		return e.ErrorCode == ""
	}
	return slices.Contains([]string{"LOAD_TIMEOUT", "WEBVIEW_UNAVAILABLE", "NETWORK", "PLAYER", "YOUTUBE_2", "YOUTUBE_5", "YOUTUBE_100", "YOUTUBE_101", "YOUTUBE_150", "YOUTUBE_153", "EXIT", "EXTERNAL"}, e.ErrorCode)
}
func CanRecord(prior []string, next string) bool {
	if slices.Contains(prior, next) {
		return true
	} // idempotent retries
	if slices.Contains(prior, "END") || slices.Contains(prior, "ERROR") {
		return false
	}
	switch next {
	case "OPEN":
		return len(prior) == 0
	case "START", "ERROR":
		return slices.Contains(prior, "OPEN")
	case "END":
		return slices.Contains(prior, "START")
	}
	return false
}

var ErrEvent = errors.New("invalid trailer lifecycle")

type EventStore struct{ DB *pgxpool.Pool }

// Record stores server-resolved identity only. No source URL, token or watch time enters this table.
func (s EventStore) Record(ctx context.Context, customer, profile string, e Event, provider, reference string) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if e.Kind == "OPEN" {
		_, err = tx.Exec(ctx, `INSERT INTO trailer_sessions(session_id,customer_ref,profile_id,content_type,content_id,provider,video_reference,opened_at) VALUES($1,$2,$3,$4,$5,$6,$7,now()) ON CONFLICT(session_id) DO NOTHING`, e.SessionID, customer, profile, e.ContentType, e.ContentID, provider, reference)
		if err != nil {
			return err
		}
	}
	var started, ended, failed *time.Time
	err = tx.QueryRow(ctx, `SELECT started_at,ended_at,error_at FROM trailer_sessions WHERE session_id=$1 AND customer_ref=$2 AND profile_id=$3 AND content_type=$4 AND content_id=$5 AND provider=$6 AND video_reference=$7 FOR UPDATE`, e.SessionID, customer, profile, e.ContentType, e.ContentID, provider, reference).Scan(&started, &ended, &failed)
	if err != nil {
		return ErrEvent
	}
	prior := []string{"OPEN"}
	if started != nil {
		prior = append(prior, "START")
	}
	if ended != nil {
		prior = append(prior, "END")
	}
	if failed != nil {
		prior = append(prior, "ERROR")
	}
	if !CanRecord(prior, e.Kind) {
		return ErrEvent
	}
	switch e.Kind {
	case "START":
		_, err = tx.Exec(ctx, `UPDATE trailer_sessions SET started_at=COALESCE(started_at,now()) WHERE session_id=$1`, e.SessionID)
	case "END":
		_, err = tx.Exec(ctx, `UPDATE trailer_sessions SET ended_at=COALESCE(ended_at,now()) WHERE session_id=$1`, e.SessionID)
	case "ERROR":
		_, err = tx.Exec(ctx, `UPDATE trailer_sessions SET error_at=COALESCE(error_at,now()),error_code=COALESCE(error_code,$2) WHERE session_id=$1`, e.SessionID, e.ErrorCode)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s EventStore) Prune(ctx context.Context) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM trailer_sessions WHERE ctid IN (
		SELECT ctid FROM trailer_sessions WHERE opened_at < now() - interval '30 days'
		ORDER BY opened_at LIMIT 10000
	)`)
	return err
}
