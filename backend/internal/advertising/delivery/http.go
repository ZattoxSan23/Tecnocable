package delivery

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	adminhttp "tecnocable-go/backend/internal/admin/adapters/http"
	admindomain "tecnocable-go/backend/internal/admin/domain"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"time"
)

type Handler struct{ Store *Store }

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, err error) {
	status, code, message := 500, "AD_DELIVERY_UNAVAILABLE", "No se pudo completar la operación publicitaria"
	switch {
	case errors.Is(err, ErrInvalid):
		status, code, message = 400, "INVALID_REQUEST", err.Error()
	case errors.Is(err, ErrConflict):
		status, code, message = 409, "AD_CONFLICT", err.Error()
	case errors.Is(err, ErrModeLocked):
		status, code, message = 409, "SALE_MODE_LOCKED", err.Error()
	case errors.Is(err, ErrBookingScheduleLocked):
		status, code, message = 409, "BOOKING_SCHEDULE_LOCKED", err.Error()
	case errors.Is(err, ErrScheduleConflict):
		status, code, message = 409, "SALE_SCHEDULE_CONFLICT", err.Error()
	case errors.Is(err, ErrVersionConflict):
		status, code, message = 409, "VERSION_CONFLICT", err.Error()
	case errors.Is(err, ErrIdempotencyConflict):
		status, code, message = 409, "IDEMPOTENCY_CONFLICT", err.Error()
	case errors.Is(err, ErrNotFound):
		status, code, message = 404, "NOT_FOUND", err.Error()
	case errors.Is(err, ErrReviewChanged):
		status, code, message = 409, "REVIEW_CHANGED", err.Error()
	}
	if status == http.StatusInternalServerError {
		slog.Error("advertising request failed", "error", err)
	}
	reply(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	return decodeBounded(w, r, v, 64*1024)
}
func decodeOrder(w http.ResponseWriter, r *http.Request, v any) bool {
	return decodeBounded(w, r, v, 256*1024)
}
func decodeBounded(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		fail(w, ErrInvalid)
		return false
	}
	if d.Decode(new(any)) != io.EOF {
		fail(w, ErrInvalid)
		return false
	}
	return true
}
func allow(w http.ResponseWriter, r *http.Request, p admindomain.Permission) bool {
	if !adminhttp.Actor(r.Context()).Role.Allows(p) {
		reply(w, 403, map[string]any{"error": map[string]string{"code": "FORBIDDEN", "message": "No tienes permiso para esta operación"}})
		return false
	}
	return true
}
func (h Handler) Policy(w http.ResponseWriter, r *http.Request) {
	permission := admindomain.PermissionManageCatalog
	if r.Method == "PUT" {
		permission = admindomain.PermissionManageConfiguration
	}
	if !allow(w, r, permission) {
		return
	}
	if r.Method == "PUT" {
		var p Policy
		if !decode(w, r, &p) {
			return
		}
		v, err := h.Store.SetPolicy(r.Context(), p, adminhttp.Actor(r.Context()).ID)
		if err != nil {
			if errors.Is(err, ErrVersionConflict) {
				reply(w, 409, map[string]any{"error": map[string]string{"code": "VERSION_CONFLICT", "message": err.Error()}, "current": v})
				return
			}
			fail(w, err)
			return
		}
		reply(w, 200, v)
		return
	}
	v, err := h.Store.Policy(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, v)
}
func (h Handler) Capabilities(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	p, err := h.Store.Policy(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, map[string]any{"version": 3, "review_required": true, "timezone": "America/Lima", "playback": map[string]any{"min_interval_seconds": minPlaybackIntervalSeconds, "max_interval_seconds": maxPlaybackIntervalSeconds, "interval_step_seconds": playbackIntervalStepSeconds, "interval_options_seconds": []int{300, 600, 900, 1800, 3600, 7200, 10800, 14400}, "display_seconds": map[string]int{"min": 3, "max": 30}, "entry_grace_seconds": map[string]int{"min": 30, "max": 300}}, "orders": map[string]int{"max_duration_days": 366, "max_schedule_hours": 8784}, "inventory": map[string]int{"default_parts": p.DefaultParts, "min_parts": 1, "max_parts": 8, "max_booking_days": 31, "max_booking_hours": 744}, "report_max_days": 31, "business_settings": map[string]any{"max_dayparts": 12, "max_suggested_packages": 12, "daypart_id_max_length": 40, "daypart_name_max_length": 80, "start_hour": map[string]int{"min": 0, "max": 23}, "end_hour": map[string]int{"min": 1, "max": 24}, "overnight_supported": true, "package_modes": []string{"SHARE", "IMPRESSIONS", "REACH"}, "package_paces": []string{"ASAP", "EVEN"}, "package_goal_max": 100000000, "package_per_profile_cap_max": 100}})
}

func (h Handler) CompileSchedule(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	var input ScheduleDraftV2
	if !decodeOrder(w, r, &input) {
		return
	}
	result, err := CompileSaleSchedule(input)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, result)
}
func (h Handler) HourCapacity(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageConfiguration) {
		return
	}
	var input struct {
		Hour            time.Time `json:"hour"`
		CapacityParts   int       `json:"capacity_parts"`
		ExpectedVersion int       `json:"expected_version"`
	}
	if !decode(w, r, &input) {
		return
	}
	v, err := h.Store.SetHourCapacity(r.Context(), input.Hour, input.CapacityParts, input.ExpectedVersion, adminhttp.Actor(r.Context()).ID)
	if err != nil {
		if errors.Is(err, ErrVersionConflict) {
			reply(w, 409, map[string]any{"error": map[string]string{"code": "VERSION_CONFLICT", "message": err.Error()}, "current": v})
			return
		}
		fail(w, err)
		return
	}
	reply(w, 200, v)
}
func (h Handler) Diagnostics(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	id := r.PathValue("order_id")
	if _, err := uuid.Parse(id); err != nil {
		fail(w, ErrInvalid)
		return
	}
	v, err := h.Store.Diagnostics(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, v)
}
func (h Handler) Simulate(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	var input SimulationRequest
	if !decodeOrder(w, r, &input) {
		return
	}
	result, err := h.Store.Simulate(r.Context(), input)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, result)
}
func (h Handler) ScheduleHistory(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	v, err := h.Store.ScheduleHistory(r.Context(), r.PathValue("order_id"))
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, map[string]any{"items": v})
}
func (h Handler) Orders(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	if r.Method == "GET" {
		v, err := h.Store.Orders(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, 200, map[string]any{"items": v, "as_of": h.Store.now(), "timezone": "America/Lima"})
		return
	}
	id := r.PathValue("order_id")
	if id != "" {
		if _, err := uuid.Parse(id); err != nil {
			fail(w, ErrInvalid)
			return
		}
	}
	if r.Method == "DELETE" {
		if id == "" {
			fail(w, ErrInvalid)
			return
		}
		err := h.Store.DeleteOrder(r.Context(), id, adminhttp.Actor(r.Context()).ID)
		if err != nil {
			if errors.Is(err, ErrOrderHasConfirmations) {
				reply(w, 409, map[string]any{"error": map[string]string{"code": "ORDER_HAS_CONFIRMATIONS", "message": err.Error()}})
				return
			}
			if errors.Is(err, ErrNotFound) {
				fail(w, err)
				return
			}
			fail(w, err)
			return
		}
		reply(w, 200, map[string]bool{"deleted": true})
		return
	}
	var o Order
	if !decodeOrder(w, r, &o) {
		return
	}
	o.requireReview = o.Status == "ACTIVE"
	v, err := h.Store.SaveOrder(r.Context(), id, o, adminhttp.Actor(r.Context()).ID)
	if err != nil {
		if errors.Is(err, ErrVersionConflict) {
			reply(w, 409, map[string]any{"error": map[string]string{"code": "VERSION_CONFLICT", "message": err.Error()}, "current": v})
			return
		}
		fail(w, err)
		return
	}
	reply(w, 200, v)
}
func (h Handler) ReprogramOrder(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	id := r.PathValue("order_id")
	if _, err := uuid.Parse(id); err != nil {
		fail(w, ErrInvalid)
		return
	}
	var change ScheduleChange
	if !decodeOrder(w, r, &change) {
		return
	}
	change.Order.requireReview = change.Order.Status == "ACTIVE"
	v, err := h.Store.ReprogramOrder(r.Context(), id, change, adminhttp.Actor(r.Context()).ID)
	if err != nil {
		var conflict *BookingConflictError
		if errors.As(err, &conflict) {
			reply(w, 409, map[string]any{"error": map[string]string{"code": "AD_CONFLICT", "message": "No hay capacidad suficiente en las horas indicadas"}, "conflicts": conflict.Hours})
			return
		}
		if errors.Is(err, ErrVersionConflict) {
			reply(w, 409, map[string]any{"error": map[string]string{"code": "VERSION_CONFLICT", "message": err.Error()}, "current": v})
			return
		}
		fail(w, err)
		return
	}
	reply(w, 200, v)
}
func (h Handler) PreviewSchedule(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	id := r.PathValue("order_id")
	if _, err := uuid.Parse(id); err != nil {
		fail(w, ErrInvalid)
		return
	}
	var change ScheduleChange
	if !decodeOrder(w, r, &change) {
		return
	}
	v, err := h.Store.PreviewSchedule(r.Context(), id, change)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, v)
}
func (h Handler) WithdrawOrder(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	id := r.PathValue("order_id")
	if _, err := uuid.Parse(id); err != nil {
		fail(w, ErrInvalid)
		return
	}
	var body struct {
		ExpectedVersion int `json:"expected_version"`
	}
	if !decode(w, r, &body) {
		return
	}
	if err := h.Store.WithdrawOrder(r.Context(), id, body.ExpectedVersion, adminhttp.Actor(r.Context()).ID); err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, map[string]bool{"withdrawn": true})
}
func (h Handler) WithdrawPreview(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	v, err := h.Store.PreviewWithdrawal(r.Context(), r.PathValue("order_id"))
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, v)
}
func (h Handler) Bookings(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	var b Booking
	if !decode(w, r, &b) {
		return
	}
	if _, err := uuid.Parse(b.OrderID); err != nil {
		fail(w, ErrInvalid)
		return
	}
	var err error
	if r.Method == "DELETE" {
		err = h.Store.ReleaseBooking(r.Context(), b, adminhttp.Actor(r.Context()).ID)
	} else {
		err = h.Store.Book(r.Context(), b, adminhttp.Actor(r.Context()).ID)
	}
	if err != nil {
		var bookingConflict *BookingConflictError
		if errors.As(err, &bookingConflict) {
			reply(w, 409, map[string]any{"error": map[string]string{"code": "AD_CONFLICT", "message": err.Error()}, "conflicts": bookingConflict.Hours})
			return
		}
		fail(w, err)
		return
	}
	reply(w, 200, map[string]bool{"saved": true})
}
func rangeParams(r *http.Request, now time.Time) (time.Time, time.Time, error) {
	from, to := now.Add(-7*24*time.Hour).Truncate(time.Hour), now.Truncate(time.Hour).Add(time.Hour)
	var err error
	if x := r.URL.Query().Get("from"); x != "" {
		from, err = time.Parse(time.RFC3339, x)
		if err != nil {
			return from, to, ErrInvalid
		}
	}
	if x := r.URL.Query().Get("to"); x != "" {
		to, err = time.Parse(time.RFC3339, x)
		if err != nil {
			return from, to, ErrInvalid
		}
	}
	if !to.After(from) || to.Sub(from) > 31*24*time.Hour {
		return from, to, ErrInvalid
	}
	return from, to, nil
}
func (h Handler) Inventory(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	from, to, err := rangeParams(r, h.Store.now())
	if err != nil {
		fail(w, err)
		return
	}
	v, err := h.Store.Inventory(r.Context(), from, to)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, map[string]any{"items": v, "timezone": "America/Lima"})
}
func (h Handler) Select(w http.ResponseWriter, r *http.Request) {
	var input struct {
		PlaybackID string `json:"playback_id"`
	}
	if !decode(w, r, &input) {
		return
	}
	profile := r.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(input.PlaybackID); err != nil {
		fail(w, ErrInvalid)
		return
	}
	if _, err := uuid.Parse(profile); err != nil {
		fail(w, ErrInvalid)
		return
	}
	v, err := h.Store.Select(r.Context(), authhttp.CustomerRef(r.Context()), profile, input.PlaybackID)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, map[string]any{"item": v, "server_time": h.Store.now()})
}
func (h Handler) Opportunity(w http.ResponseWriter, r *http.Request) {
	id, profile := r.PathValue("opportunity_id"), r.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(id); err != nil {
		fail(w, ErrInvalid)
		return
	}
	if _, err := uuid.Parse(profile); err != nil {
		fail(w, ErrInvalid)
		return
	}
	customer := authhttp.CustomerRef(r.Context())
	var err error
	switch r.PathValue("action") {
	case "authorize":
		var o *Opportunity
		o, err = h.Store.Authorize(r.Context(), customer, profile, id)
		if err == nil {
			reply(w, 200, map[string]any{"item": o, "server_time": h.Store.now(), "start_before": o.AuthorizedAt.Add(15 * time.Second)})
			return
		}
	case "confirm":
		var input struct {
			VisibleMS  int       `json:"visible_ms"`
			ObservedAt time.Time `json:"observed_at"`
		}
		if !decode(w, r, &input) {
			return
		}
		err = h.Store.Confirm(r.Context(), customer, profile, id, input.VisibleMS, input.ObservedAt)
	case "visible":
		err = h.Store.MarkVisible(r.Context(), customer, profile, id)
	case "finish":
		err = h.Store.Finish(r.Context(), customer, profile, id)
	default:
		err = ErrNotFound
	}
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, map[string]bool{"accepted": true})
}
func (h Handler) Uncertain(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageConfiguration) {
		return
	}
	if r.Method == "POST" {
		id := r.PathValue("opportunity_id")
		if _, err := uuid.Parse(id); err != nil {
			fail(w, ErrInvalid)
			return
		}
		if err := h.Store.ReleaseUncertain(r.Context(), id, adminhttp.Actor(r.Context()).ID); err != nil {
			fail(w, err)
			return
		}
		reply(w, 200, map[string]bool{"released": true})
		return
	}
	rows, err := h.Store.db.Query(r.Context(), `SELECT id::text,order_id::text,created_at,expires_at FROM ad_delivery_opportunities WHERE state='UNCERTAIN' ORDER BY created_at LIMIT 1000`)
	if err != nil {
		fail(w, err)
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, order string
		var at, expiry time.Time
		if err = rows.Scan(&id, &order, &at, &expiry); err != nil {
			fail(w, err)
			return
		}
		items = append(items, map[string]any{"id": id, "order_id": order, "created_at": at, "release_after": expiry})
	}
	if err = rows.Err(); err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, map[string]any{"items": items})
}
func (h Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	now := h.Store.now()
	from, to, err := rangeParams(r, now)
	if !r.URL.Query().Has("to") {
		to = now
	}
	if err != nil || from.After(now) || (r.URL.Query().Has("to") && to.After(now)) {
		fail(w, ErrInvalid)
		return
	}
	order := r.URL.Query().Get("order_id")
	if order != "" {
		if _, err = uuid.Parse(order); err != nil {
			fail(w, ErrInvalid)
			return
		}
	}
	report, err := h.Store.Analytics(r.Context(), AnalyticsFilter{From: from, To: to, OrderID: order, Advertiser: r.URL.Query().Get("advertiser")})
	if err != nil {
		fail(w, err)
		return
	}
	if r.URL.Query().Get("format") == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="publicidad.csv"`)
		out := csv.NewWriter(w)
		out.Write([]string{"hora_utc", "asignadas", "impresiones", "perfiles_unicos_no_sumables", "extras_sin_cobro", "inciertas"})
		for _, p := range report.Points {
			out.Write([]string{p.Hour.Format(time.RFC3339), strconv.FormatInt(p.Assigned, 10), strconv.FormatInt(p.Impressions, 10), strconv.FormatInt(p.Reach, 10), strconv.FormatInt(p.Extra, 10), strconv.FormatInt(p.Uncertain, 10)})
		}
		out.Flush()
		return
	}
	reply(w, 200, report)
}

func (h Handler) Overview(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	v, err := h.Store.Overview(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, v)
}
func (h Handler) Advertisers(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	limit := 25
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 25 {
			fail(w, ErrInvalid)
			return
		}
		limit = n
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 120 {
		fail(w, ErrInvalid)
		return
	}
	items, err := h.Store.Advertisers(r.Context(), q, limit)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, map[string]any{"items": items})
}
func (h Handler) BusinessSettings(w http.ResponseWriter, r *http.Request) {
	permission := admindomain.PermissionManageCatalog
	if r.Method == "PUT" {
		permission = admindomain.PermissionManageConfiguration
	}
	if !allow(w, r, permission) {
		return
	}
	if r.Method == "PUT" {
		var input BusinessSettings
		if !decode(w, r, &input) {
			return
		}
		saved, err := h.Store.SetBusinessSettings(r.Context(), input, adminhttp.Actor(r.Context()).ID)
		if errors.Is(err, ErrVersionConflict) {
			reply(w, 409, map[string]any{"error": map[string]string{"code": "VERSION_CONFLICT", "message": err.Error()}, "current": saved})
			return
		}
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, 200, saved)
		return
	}
	v, err := h.Store.BusinessSettings(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, v)
}

func (h Handler) CheckOrder(w http.ResponseWriter, r *http.Request) {
	if !allow(w, r, admindomain.PermissionManageCatalog) {
		return
	}
	var o Order
	if !decodeOrder(w, r, &o) {
		return
	}
	report, err := h.Store.Readiness(r.Context(), o)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, 200, report)
}
