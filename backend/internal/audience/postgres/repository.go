package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tecnocable-go/backend/internal/audience"
)

var ErrInvalid = errors.New("invalid audience event")
var ErrForbidden = errors.New("profile forbidden")
var ErrSessionNotFound = errors.New("audience session not found")

type Repository struct {
	DB  *pgxpool.Pool
	Now func() time.Time
}

func NewRepository(db *pgxpool.Pool) Repository { return Repository{DB: db, Now: time.Now} }

type Event struct {
	ProfileID         string           `json:"profile_id"`
	SessionID         string           `json:"session_id"`
	Sequence          int64            `json:"sequence"`
	ElapsedRealtimeMS int64            `json:"elapsed_realtime_ms"`
	State             audience.State   `json:"state"`
	Foreground        bool             `json:"foreground"`
	Section           audience.Section `json:"section"`
}

func (e Event) Validate() error {
	if _, err := uuid.Parse(e.ProfileID); err != nil {
		return ErrInvalid
	}
	if _, err := uuid.Parse(e.SessionID); err != nil {
		return ErrInvalid
	}
	if e.Sequence < 1 || e.ElapsedRealtimeMS < 0 || !e.State.Valid() || (e.Section != "" && !e.Section.Valid()) || (e.State == audience.Browsing && e.Section == "") {
		return ErrInvalid
	}
	return nil
}

type Result struct {
	Accepted                 bool           `json:"accepted"`
	Duplicate                bool           `json:"duplicate"`
	ServerTime               time.Time      `json:"server_time"`
	WatchedSeconds           float64        `json:"watched_seconds"`
	SessionWatchedSeconds    float64        `json:"session_watched_seconds"`
	ContinuousPlayingSeconds float64        `json:"continuous_playing_seconds"`
	SessionState             audience.State `json:"session_state"`
	SessionStartedAt         time.Time      `json:"session_started_at"`
	HeartbeatIntervalSeconds int            `json:"heartbeat_interval_seconds"`
	PresenceTTLSeconds       int            `json:"presence_ttl_seconds"`
}
type PlaybackSession struct {
	SessionID, ProfileID, CustomerRef, ContentType, ContentID string
	State                                                     audience.State
	Foreground                                                bool
	Closed                                                    bool
	UpdatedAt, StartedAt                                      time.Time
	LeaseExpiresAt                                            *time.Time
	WatchedSeconds, ContinuousPlayingSeconds                  float64
}

func (s PlaybackSession) FreshPlaying(now time.Time) bool {
	return !s.Closed && s.State == audience.Playing && s.Foreground && !s.UpdatedAt.After(now) && now.Sub(s.UpdatedAt) < audience.PresenceTTL && s.LeaseExpiresAt != nil && now.Before(*s.LeaseExpiresAt)
}

// RegisterPlayback receives only content metadata already authorized by playback.Create.
func (r Repository) RegisterPlayback(ctx context.Context, customerRef, profileID, sessionID, contentType, contentID string) error {
	now := r.Now().UTC()
	_, err := r.DB.Exec(ctx, `INSERT INTO audience_sessions(session_id,customer_ref,profile_id,content_type,content_id,started_at,updated_at,lease_expires_at) VALUES($1,$2,$3,$4,$5,$6,$6,$7) ON CONFLICT(session_id) DO NOTHING`, sessionID, customerRef, profileID, contentType, contentID, now, now.Add(audience.PresenceTTL))
	return err
}

func (r Repository) RefreshPlayback(ctx context.Context, customerRef, sessionID string) error {
	_, err := r.DB.Exec(ctx, `UPDATE audience_sessions SET lease_expires_at=$3 WHERE session_id=$1 AND customer_ref=$2 AND NOT closed`, sessionID, customerRef, r.Now().UTC().Add(audience.PresenceTTL))
	return err
}

func (r Repository) PlaybackContext(ctx context.Context, customerRef, profileID, playbackID string) (PlaybackSession, error) {
	var s PlaybackSession
	err := r.DB.QueryRow(ctx, `SELECT session_id::text,profile_id::text,customer_ref,content_type,content_id::text,state,foreground,closed,updated_at,started_at,watched_seconds,continuous_playing_seconds,lease_expires_at FROM audience_sessions WHERE session_id=$1 AND customer_ref=$2 AND profile_id=$3 AND content_id IS NOT NULL`, playbackID, customerRef, profileID).Scan(&s.SessionID, &s.ProfileID, &s.CustomerRef, &s.ContentType, &s.ContentID, &s.State, &s.Foreground, &s.Closed, &s.UpdatedAt, &s.StartedAt, &s.WatchedSeconds, &s.ContinuousPlayingSeconds, &s.LeaseExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrSessionNotFound
	}
	return s, err
}

func (r Repository) ClosePlayback(ctx context.Context, customerRef, sessionID string) error {
	_, err := r.DB.Exec(ctx, `UPDATE audience_sessions SET state='STOPPED',foreground=false,closed=true,updated_at=$3 WHERE session_id=$1 AND customer_ref=$2`, sessionID, customerRef, r.Now().UTC())
	return err
}

func (r Repository) Record(ctx context.Context, customerRef string, e Event) (Result, error) {
	if err := e.Validate(); err != nil {
		return Result{}, err
	}
	now := r.Now().UTC()
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback(ctx)
	// The clock row is also the profile-wide lock, so two devices cannot double-credit overlap.
	var owned bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM profiles WHERE id=$1 AND customer_ref=$2)`, e.ProfileID, customerRef).Scan(&owned)
	if err != nil {
		return Result{}, err
	}
	if !owned {
		return Result{}, ErrForbidden
	}
	_, err = tx.Exec(ctx, `INSERT INTO audience_profile_clock(profile_id,customer_ref,watched_seconds,updated_at) VALUES($1,$2,0,$3) ON CONFLICT(profile_id) DO NOTHING`, e.ProfileID, customerRef, now)
	if err != nil {
		return Result{}, err
	}
	var total float64
	var lastCredit *time.Time
	err = tx.QueryRow(ctx, `SELECT watched_seconds,last_credit_at FROM audience_profile_clock WHERE profile_id=$1 FOR UPDATE`, e.ProfileID).Scan(&total, &lastCredit)
	if err != nil {
		return Result{}, err
	}
	var session PlaybackSession
	var sequence, mono int64
	var section *string
	var closed, playStarted bool
	err = tx.QueryRow(ctx, `SELECT session_id::text,profile_id::text,customer_ref,COALESCE(content_type,''),COALESCE(content_id::text,''),state,foreground,updated_at,started_at,watched_seconds,continuous_playing_seconds,last_sequence,elapsed_realtime_ms,section,closed,play_started,lease_expires_at FROM audience_sessions WHERE session_id=$1 FOR UPDATE`, e.SessionID).Scan(&session.SessionID, &session.ProfileID, &session.CustomerRef, &session.ContentType, &session.ContentID, &session.State, &session.Foreground, &session.UpdatedAt, &session.StartedAt, &session.WatchedSeconds, &session.ContinuousPlayingSeconds, &sequence, &mono, &section, &closed, &playStarted, &session.LeaseExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if e.State != audience.Browsing || !e.Foreground {
			return Result{}, ErrSessionNotFound
		}
		_, err = tx.Exec(ctx, `INSERT INTO audience_sessions(session_id,customer_ref,profile_id,state,foreground,section,last_sequence,elapsed_realtime_ms,started_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9)`, e.SessionID, customerRef, e.ProfileID, e.State, e.Foreground, e.Section, e.Sequence, e.ElapsedRealtimeMS, now)
		if err != nil {
			return Result{}, err
		}
		session = PlaybackSession{SessionID: e.SessionID, ProfileID: e.ProfileID, CustomerRef: customerRef, State: e.State, Foreground: e.Foreground, UpdatedAt: now, StartedAt: now}
		if err = recordSection(tx, ctx, e.ProfileID, now, e.Section, 0, 1); err != nil {
			return Result{}, err
		}
	} else if err != nil {
		return Result{}, err
	} else {
		if session.CustomerRef != customerRef || session.ProfileID != e.ProfileID {
			return Result{}, ErrForbidden
		}
		if closed {
			return Result{}, ErrSessionNotFound
		}
		if session.ContentID != "" && (session.LeaseExpiresAt == nil || now.After(*session.LeaseExpiresAt)) {
			return Result{}, ErrSessionNotFound
		}
		if e.State.Video() && session.ContentID == "" {
			return Result{}, ErrSessionNotFound
		}
		if session.ContentID != "" && e.State == audience.Browsing {
			return Result{}, ErrInvalid
		}
		if e.Sequence <= sequence {
			if err = tx.Commit(ctx); err != nil {
				return Result{}, err
			}
			return Result{Accepted: false, Duplicate: true, ServerTime: now, WatchedSeconds: total, SessionWatchedSeconds: session.WatchedSeconds, ContinuousPlayingSeconds: session.ContinuousPlayingSeconds, SessionState: session.State, SessionStartedAt: session.StartedAt, HeartbeatIntervalSeconds: 30, PresenceTTLSeconds: 90}, nil
		}
		if e.ElapsedRealtimeMS < mono {
			return Result{}, ErrInvalid
		}
		duration := audience.CreditInterval(session.UpdatedAt, now, mono, e.ElapsedRealtimeMS, session.State, e.State, session.Foreground && e.Foreground)
		if e.State == audience.Playing && e.Foreground && duration > 0 {
			session.ContinuousPlayingSeconds += duration.Seconds()
		} else if e.State != audience.Playing || !e.Foreground || now.Sub(session.UpdatedAt) > audience.PresenceTTL {
			session.ContinuousPlayingSeconds = 0
		}
		if duration > 0 {
			intervalStart := now.Add(-duration)
			session.WatchedSeconds += duration.Seconds()
			floor := time.Time{}
			if lastCredit != nil {
				floor = *lastCredit
			}
			merged := audience.UnionCredit(intervalStart, now, floor)
			if merged.Credit > 0 {
				total += merged.Credit.Seconds()
				_, err = tx.Exec(ctx, `UPDATE audience_profile_clock SET watched_seconds=$2,last_credit_at=$3,updated_at=$3 WHERE profile_id=$1`, e.ProfileID, total, now)
				if err != nil {
					return Result{}, err
				}
				for _, piece := range audience.SplitHours(merged.Start, merged.End) {
					if err = recordHour(tx, ctx, e.ProfileID, piece); err != nil {
						return Result{}, err
					}
				}
			}
			// Attribute each sub-interval to the newest recorded PLAYING session that
			// had already started; the global clock remains unchanged.
			if merged.Credit > 0 {
				if err = recordPrimaryContent(tx, ctx, e.ProfileID, now, merged, session.ContentType, session.ContentID); err != nil {
					return Result{}, err
				}
			}
		}
		if session.State == audience.Browsing && session.Foreground && section != nil && now.Sub(session.UpdatedAt) <= audience.PresenceTTL {
			nav := now.Sub(session.UpdatedAt)
			monoDelta := time.Duration(e.ElapsedRealtimeMS-mono) * time.Millisecond
			if nav > monoDelta {
				nav = monoDelta
			}
			if nav > 0 {
				for _, piece := range audience.SplitHours(now.Add(-nav), now) {
					if err = recordSection(tx, ctx, e.ProfileID, piece.Start, audience.Section(*section), piece.Credit.Seconds(), 0); err != nil {
						return Result{}, err
					}
				}
			}
		}
		if e.State == audience.Browsing && (session.State != audience.Browsing || section == nil || *section != string(e.Section)) {
			if err = recordSection(tx, ctx, e.ProfileID, now, e.Section, 0, 1); err != nil {
				return Result{}, err
			}
		}
		if session.ContentID != "" && !playStarted && e.State == audience.Playing {
			if err = recordContent(tx, ctx, e.ProfileID, session.ContentType, session.ContentID, audience.Interval{Start: now, End: now}, 1); err != nil {
				return Result{}, err
			}
			_, err = tx.Exec(ctx, `INSERT INTO audience_hourly(hour,starts) VALUES(date_trunc('hour',$1::timestamptz),1) ON CONFLICT(hour) DO UPDATE SET starts=audience_hourly.starts+1`, now)
			if err != nil {
				return Result{}, err
			}
			playStarted = true
		}
		_, err = tx.Exec(ctx, `UPDATE audience_sessions SET state=$2,foreground=$3,section=NULLIF($4,''),last_sequence=$5,elapsed_realtime_ms=$6,watched_seconds=$7,continuous_playing_seconds=$8,updated_at=$9,play_started=$10 WHERE session_id=$1`, e.SessionID, e.State, e.Foreground, e.Section, e.Sequence, e.ElapsedRealtimeMS, session.WatchedSeconds, session.ContinuousPlayingSeconds, now, playStarted)
		if err != nil {
			return Result{}, err
		}
		session.State = e.State
	}
	if err = tx.Commit(ctx); err != nil {
		return Result{}, fmt.Errorf("commit audience event: %w", err)
	}
	return Result{Accepted: true, ServerTime: now, WatchedSeconds: total, SessionWatchedSeconds: session.WatchedSeconds, ContinuousPlayingSeconds: session.ContinuousPlayingSeconds, SessionState: session.State, SessionStartedAt: session.StartedAt, HeartbeatIntervalSeconds: 30, PresenceTTLSeconds: 90}, nil
}

func recordPrimaryContent(tx pgx.Tx, ctx context.Context, profileID string, now time.Time, interval audience.Interval, fallbackType, fallbackID string) error {
	rows, err := tx.Query(ctx, `SELECT started_at,content_type,content_id::text FROM audience_sessions WHERE profile_id=$1 AND content_id IS NOT NULL AND state='PLAYING' AND foreground AND NOT closed AND lease_expires_at >= $2 AND updated_at >= $2::timestamptz - interval '90 seconds' AND started_at < $3 ORDER BY started_at,session_id`, profileID, now, interval.End)
	if err != nil {
		return err
	}
	type candidate struct {
		start   time.Time
		typ, id string
	}
	candidates := make([]candidate, 0, 2)
	for rows.Next() {
		var c candidate
		if err = rows.Scan(&c.start, &c.typ, &c.id); err != nil {
			break
		}
		candidates = append(candidates, c)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return err
	}
	cursor := interval.Start
	typ, id := fallbackType, fallbackID
	write := func(end time.Time) error {
		for _, piece := range audience.SplitHours(cursor, end) {
			if err := recordContent(tx, ctx, profileID, typ, id, piece, 0); err != nil {
				return err
			}
		}
		cursor = end
		return nil
	}
	for _, c := range candidates {
		if !c.start.After(cursor) {
			typ, id = c.typ, c.id
			continue
		}
		if err = write(c.start); err != nil {
			return err
		}
		typ, id = c.typ, c.id
	}
	return write(interval.End)
}

func recordHour(tx pgx.Tx, ctx context.Context, profileID string, p audience.Interval) error {
	_, err := tx.Exec(ctx, `INSERT INTO audience_hourly(hour,watched_seconds) VALUES(date_trunc('hour',$1::timestamptz),$2) ON CONFLICT(hour) DO UPDATE SET watched_seconds=audience_hourly.watched_seconds+EXCLUDED.watched_seconds`, p.Start, p.Credit.Seconds())
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO audience_hourly_profiles(hour,profile_id) VALUES(date_trunc('hour',$1::timestamptz),$2) ON CONFLICT DO NOTHING`, p.Start, profileID)
	return err
}
func recordContent(tx pgx.Tx, ctx context.Context, profileID, typ, id string, p audience.Interval, starts int) error {
	_, err := tx.Exec(ctx, `INSERT INTO audience_content_hourly(hour,content_type,content_id,profile_id,watched_seconds,starts) VALUES(date_trunc('hour',$1::timestamptz),$2,$3,$4,$5,$6) ON CONFLICT(hour,content_type,content_id,profile_id) DO UPDATE SET watched_seconds=audience_content_hourly.watched_seconds+EXCLUDED.watched_seconds,starts=audience_content_hourly.starts+EXCLUDED.starts`, p.Start, typ, id, profileID, p.Credit.Seconds(), starts)
	return err
}
func recordSection(tx pgx.Tx, ctx context.Context, profileID string, at time.Time, section audience.Section, seconds float64, visits int) error {
	_, err := tx.Exec(ctx, `INSERT INTO audience_section_hourly(hour,section,profile_id,navigation_seconds,visits) VALUES(date_trunc('hour',$1::timestamptz),$2,$3,$4,$5) ON CONFLICT(hour,section,profile_id) DO UPDATE SET navigation_seconds=audience_section_hourly.navigation_seconds+EXCLUDED.navigation_seconds,visits=audience_section_hourly.visits+EXCLUDED.visits`, at, section, profileID, seconds, visits)
	return err
}
