package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"tecnocable-go/backend/internal/admin/application"
	"time"
)

func (r Repository) ActiveRatingPolicy(ctx context.Context) (application.RatingPolicy, error) {
	var policy application.RatingPolicy
	rows, err := r.database.Query(ctx, `SELECT v.version,v.reason,v.created_by,v.created_at,r.provider,r.country,r.system,r.media_type,r.raw_rating,r.level FROM rating_policy_versions v JOIN rating_policy_rules r USING(version) WHERE v.active ORDER BY r.provider,r.country,r.system,r.media_type,r.raw_rating`)
	if err != nil {
		return policy, err
	}
	defer rows.Close()
	for rows.Next() {
		var rule application.RatingRule
		if err := rows.Scan(&policy.Version, &policy.Reason, &policy.CreatedBy, &policy.CreatedAt, &rule.Provider, &rule.Country, &rule.System, &rule.MediaType, &rule.RawRating, &rule.Level); err != nil {
			return policy, err
		}
		policy.Rules = append(policy.Rules, rule)
	}
	if err := rows.Err(); err != nil {
		return policy, err
	}
	if policy.Version == "" {
		return policy, application.ErrRatingPolicyInvalid
	}
	return policy, nil
}
func (r Repository) SaveRatingPolicy(ctx context.Context, p application.RatingPolicy) (application.RatingPolicy, error) {
	if err := p.Validate(); err != nil {
		return p, err
	}
	tx, err := r.database.Begin(ctx)
	if err != nil {
		return p, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7242981)`); err != nil {
		return p, err
	}
	var current string
	if err = tx.QueryRow(ctx, `SELECT version FROM rating_policy_versions WHERE active FOR UPDATE`).Scan(&current); err != nil {
		return p, err
	}
	if current != p.PreviousVersion || current == p.Version {
		return p, application.ErrRatingPolicyChanged
	}
	var exists bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM rating_policy_versions WHERE version=$1)`, p.Version).Scan(&exists); err != nil {
		return p, err
	}
	if exists {
		return p, application.ErrRatingPolicyChanged
	}
	if _, err = tx.Exec(ctx, `UPDATE rating_policy_versions SET active=false WHERE active`); err != nil {
		return p, err
	}
	if err = tx.QueryRow(ctx, `INSERT INTO rating_policy_versions(version,reason,created_by,active) VALUES($1,$2,$3,true) RETURNING created_at`, p.Version, p.Reason, p.CreatedBy).Scan(&p.CreatedAt); err != nil {
		return p, err
	}
	for _, rule := range p.Rules {
		if _, err = tx.Exec(ctx, `INSERT INTO rating_policy_rules(version,provider,country,system,media_type,raw_rating,level) VALUES($1,$2,$3,$4,$5,$6,$7)`, p.Version, rule.Provider, rule.Country, rule.System, rule.MediaType, rule.RawRating, rule.Level); err != nil {
			return p, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return p, err
	}
	return p, nil
}
func ratingTable(kind string) string {
	return map[string]string{"movie": "movies", "series": "series"}[kind]
}
func (r Repository) RecordRatingConflicts(ctx context.Context, kind, provider, id string, candidates []application.RatingCandidate) error {
	table := ratingTable(kind)
	if table == "" {
		return application.ErrUnsupportedContentType
	}
	tx, err := r.database.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id::text,age_rating,rating_review FROM `+table+` WHERE metadata_provider=$1 AND metadata_provider_id=$2 AND archived_at IS NULL AND age_rating_source IN ('EDITORIAL_VERIFIED','TMDB_PE','TMDB_FOREIGN','EDITORIAL') FOR UPDATE`, provider, id)
	if err != nil {
		return err
	}
	type entry struct {
		id, age string
		review  []byte
	}
	var items []entry
	for rows.Next() {
		var item entry
		if err = rows.Scan(&item.id, &item.age, &item.review); err != nil {
			rows.Close()
			return err
		}
		items = append(items, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for _, item := range items {
		var saved application.RatingDecision
		if len(item.review) > 0 {
			if err = json.Unmarshal(item.review, &saved); err != nil {
				return err
			}
		}
		reason := application.RatingConflictReason(item.age, &saved, candidates)
		if reason == "" {
			continue
		}
		body, err := json.Marshal(map[string]any{"reason": reason, "detected_at": time.Now().UTC(), "candidates": candidates, "saved_age": item.age, "saved_review": saved})
		if err != nil {
			return err
		}
		// Only the review flag changes. An explicit decision clears it atomically.
		if _, err = tx.Exec(ctx, `UPDATE `+table+` SET rating_conflict=$2::jsonb WHERE id=$1`, item.id, body); err != nil {
			return fmt.Errorf("record rating conflict: %w", err)
		}
	}
	return tx.Commit(ctx)
}
func (r Repository) HasRatingConflict(ctx context.Context, kind, id string) (bool, error) {
	table := ratingTable(kind)
	if table == "" {
		return false, application.ErrUnsupportedContentType
	}
	var conflict bool
	err := r.database.QueryRow(ctx, `SELECT rating_conflict IS NOT NULL FROM `+table+` WHERE id=$1`, id).Scan(&conflict)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return conflict, err
}
