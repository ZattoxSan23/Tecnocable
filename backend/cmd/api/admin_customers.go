package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
)

// listCustomerAccounts exposes only streaming account metadata to authorized staff.
// Contract and billing records are owned by the customer provider, not this view.
func listCustomerAccounts(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := string(adminhttp.Actor(r.Context()).Role)
		if role != "SUPER_ADMIN" && role != "SUPPORT" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		page, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil || page < 1 { page = 1 }
		if page > 100000 { http.Error(w, "invalid page", http.StatusBadRequest); return }
		const size = 50
		search := strings.TrimSpace(r.URL.Query().Get("q"))
		if len(search) > 80 { http.Error(w, "invalid query", http.StatusBadRequest); return }
		includeDeactivated := r.URL.Query().Get("include_deactivated") == "true" && role == "SUPER_ADMIN"
		rows, err := db.Query(r.Context(), `WITH selected AS (
			SELECT customer_ref, username, display_name, dni, managed_by_php, created_at,
				EXISTS(SELECT 1 FROM go_account_deactivations d WHERE d.customer_ref=local_customers.customer_ref) AS deactivated
			FROM local_customers
			WHERE ($4::boolean OR NOT EXISTS(SELECT 1 FROM go_account_deactivations d WHERE d.customer_ref=local_customers.customer_ref))
			  AND ($1 = '' OR customer_ref ILIKE '%' || $1 || '%' OR username ILIKE '%' || $1 || '%' OR display_name ILIKE '%' || $1 || '%')
			ORDER BY created_at DESC, customer_ref DESC LIMIT $2 OFFSET $3
		)
		SELECT a.customer_ref, a.username, a.display_name, right(a.dni, 4), a.managed_by_php, a.created_at,
			CASE WHEN a.deactivated THEN 'DEACTIVATED'
				WHEN s.status = 'ACTIVE' AND NOT a.managed_by_php AND s.expires_at <= now() THEN 'EXPIRED'
				ELSE coalesce(s.status, CASE WHEN a.managed_by_php THEN 'SUSPENDED' ELSE 'ACTIVE' END) END,
			s.expires_at, coalesce(s.extra_screens, 0), s.extra_screens_expires_at, d.erasure_requested_at,
			(SELECT count(*) FROM profiles p WHERE p.customer_ref=a.customer_ref)
		FROM selected a LEFT JOIN customer_service_state s ON s.customer_ref=a.customer_ref
		LEFT JOIN go_account_deactivations d ON d.customer_ref=a.customer_ref
		ORDER BY a.created_at DESC, a.customer_ref DESC`, search, size+1, (page-1)*size, includeDeactivated)
		if err != nil { http.Error(w, "database unavailable", http.StatusServiceUnavailable); return }
		defer rows.Close()
		type account struct {
			CustomerRef string `json:"customer_ref"`
			Username string `json:"username"`
			DisplayName string `json:"display_name"`
			DNILast4 string `json:"dni_last4"`
			ManagedByPHP bool `json:"managed_by_php"`
			CreatedAt time.Time `json:"created_at"`
			ServiceStatus string `json:"service_status"`
			ExpiresAt *time.Time `json:"expires_at"`
			ExtraScreens int `json:"extra_screens"`
			ExtraScreensExpiresAt *time.Time `json:"extra_screens_expires_at"`
			ErasureRequestedAt *time.Time `json:"erasure_requested_at,omitempty"`
			ProfileCount int `json:"profile_count"`
		}
		items := make([]account, 0, size)
		hasMore := false
		for rows.Next() {
			var item account
			if err := rows.Scan(&item.CustomerRef, &item.Username, &item.DisplayName, &item.DNILast4,
				&item.ManagedByPHP, &item.CreatedAt, &item.ServiceStatus, &item.ExpiresAt,
				&item.ExtraScreens, &item.ExtraScreensExpiresAt, &item.ErasureRequestedAt, &item.ProfileCount); err != nil {
				http.Error(w, "database unavailable", http.StatusServiceUnavailable); return
			}
			if len(items) == size { hasMore = true; break }
			items = append(items, item)
		}
		if rows.Err() != nil { http.Error(w, "database unavailable", http.StatusServiceUnavailable); return }
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "page": page, "has_more": hasMore})
	}
}
