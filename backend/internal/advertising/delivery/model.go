package delivery

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"math"
	"strings"
	"time"
)

var ErrInvalid = errors.New("configuración publicitaria inválida")
var ErrConflict = errors.New("la capacidad o cuota solicitada ya está comprometida")
var ErrModeLocked = errors.New("Esta venta ya tiene reservas o reproducciones registradas. Para cambiar lo que se vende, inicia otra venta y pausa o cancela la anterior")
var ErrBookingScheduleLocked = errors.New("El horario y las reservas deben cambiar juntos. Abre Editar publicidad y guarda el horario nuevo")
var ErrScheduleConflict = errors.New("La publicidad no puede activarse con este horario")
var ErrNotFound = errors.New("pedido u oportunidad no encontrado")
var ErrVersionConflict = errors.New("la versión de configuración cambió; actualiza los datos antes de guardar")
var ErrIdempotencyConflict = errors.New("el identificador de solicitud ya se usó con otros datos")
var ErrOrderHasConfirmations = errors.New("la venta tiene apariciones confirmadas; no se puede eliminar, solo cancelar")
var ErrReviewChanged = errors.New("Las condiciones de la venta cambiaron. Actualiza la revisión y reconoce los riesgos antes de confirmar")

type Policy struct {
	Version           int  `json:"version"`
	IntervalSeconds   int  `json:"interval_seconds"`
	EntryGraceSeconds int  `json:"entry_grace_seconds"`
	Enabled           bool `json:"enabled"`
	DefaultParts      int  `json:"default_parts"`
	ExpectedVersion   int  `json:"expected_version,omitempty"`
}

const minPlaybackIntervalSeconds = 300
const maxPlaybackIntervalSeconds = 14400
const playbackIntervalStepSeconds = 300

func validPlaybackInterval(seconds int) bool {
	return seconds >= minPlaybackIntervalSeconds && seconds <= maxPlaybackIntervalSeconds && seconds%playbackIntervalStepSeconds == 0
}

func (p Policy) Validate() error {
	if !validPlaybackInterval(p.IntervalSeconds) {
		return ErrInvalid
	}
	if p.EntryGraceSeconds < 30 || p.EntryGraceSeconds > 300 {
		return ErrInvalid
	}
	if p.DefaultParts < 1 || p.DefaultParts > 8 {
		return ErrInvalid
	}
	return nil
}

type Order struct {
	ScheduleAllocation      *ScheduleAllocation `json:"schedule_allocation,omitempty"`
	ReviewSignature         string              `json:"review_signature,omitempty"`
	AcknowledgedRisks       []string            `json:"acknowledged_risks,omitempty"`
	requireReview           bool
	ID                      string          `json:"id"`
	Version                 int             `json:"version"`
	ExpectedVersion         int             `json:"expected_version,omitempty"`
	RequestID               string          `json:"request_id,omitempty"`
	AllowedHours            []time.Time     `json:"allowed_hours,omitempty"`
	ScheduleRule            json.RawMessage `json:"schedule_rule,omitempty"`
	WithdrawnAt             *time.Time      `json:"withdrawn_at,omitempty"`
	CampaignID              string          `json:"campaign_id"`
	Name                    string          `json:"name"`
	Advertiser              string          `json:"advertiser"`
	Mode                    string          `json:"mode"`
	Goal                    int64           `json:"goal"`
	Status                  string          `json:"status"`
	StartsAt                time.Time       `json:"starts_at"`
	EndsAt                  time.Time       `json:"ends_at"`
	Pace                    string          `json:"pace"`
	PerProfileCap           int             `json:"per_profile_cap"`
	PriceMinor              int64           `json:"price_minor"`
	Currency                string          `json:"currency"`
	Confirmed               int64           `json:"confirmed"`
	Reserved                int64           `json:"reserved"`
	Uncertain               int64           `json:"uncertain"`
	Extra                   int64           `json:"extra"`
	Impressions             int64           `json:"impressions"`
	Reach                   int64           `json:"reach"`
	EffectiveStatus         string          `json:"effective_status"`
	DeliveryTerms           json.RawMessage `json:"delivery_terms,omitempty"`
	DeliveryTermsReviewedAt *time.Time      `json:"delivery_terms_reviewed_at,omitempty"`
	DeliveryTermsReviewedBy string          `json:"delivery_terms_reviewed_by,omitempty"`
}

func (o Order) Validate() error {
	if o.ID != "" {
		if _, err := uuid.Parse(o.ID); err != nil {
			return ErrInvalid
		}
	}
	if _, err := uuid.Parse(o.CampaignID); err != nil {
		return ErrInvalid
	}
	if strings.TrimSpace(o.Name) == "" || len(o.Name) > 120 || strings.TrimSpace(o.Advertiser) == "" || len(o.Advertiser) > 120 {
		return ErrInvalid
	}
	if o.Mode != "SHARE" && o.Mode != "IMPRESSIONS" && o.Mode != "REACH" {
		return ErrInvalid
	}
	if (o.Mode == "SHARE" && o.Goal != 0) || (o.Mode != "SHARE" && (o.Goal < 1 || o.Goal > 100000000)) {
		return ErrInvalid
	}
	if o.StartsAt.IsZero() || !o.EndsAt.After(o.StartsAt) || o.EndsAt.Sub(o.StartsAt) > 366*24*time.Hour {
		return ErrInvalid
	}
	if o.Pace != "ASAP" && o.Pace != "EVEN" {
		return ErrInvalid
	}
	if o.Status != "DRAFT" && o.Status != "ACTIVE" && o.Status != "PAUSED" && o.Status != "CANCELED" {
		return ErrInvalid
	}
	if o.PerProfileCap < 0 || o.PerProfileCap > 100 || o.PriceMinor < 0 || o.Currency != "PEN" {
		return ErrInvalid
	}
	if len(o.AllowedHours) > 8784 {
		return ErrInvalid
	}
	for i, h := range o.AllowedHours {
		if !h.Equal(h.Truncate(time.Hour)) || h.Before(o.StartsAt) || h.Add(time.Hour).After(o.EndsAt) || (i > 0 && !h.After(o.AllowedHours[i-1])) {
			return ErrInvalid
		}
	}
	if err := validateScheduleRule(o); err != nil {
		return err
	}
	return nil
}
func (o Order) WithEffectiveCommercialOptions() Order {
	switch o.Mode {
	case "SHARE":
		o.Pace = "ASAP"
	case "REACH":
		o.PerProfileCap = 1
	}
	return o
}

func (o Order) AllowedBy(now time.Time) int64 {
	if o.Pace != "EVEN" || o.Mode == "SHARE" {
		return o.Goal
	}
	fraction := math.Max(0, math.Min(1, now.Sub(o.StartsAt).Seconds()/o.EndsAt.Sub(o.StartsAt).Seconds()))
	return min(o.Goal, int64(math.Ceil(float64(o.Goal)*fraction)))
}
func validateBooking(from, to time.Time, slots int) error {
	if slots < 1 || slots > 8 || from.IsZero() || !to.After(from) || to.Sub(from) > 31*24*time.Hour || !from.Equal(from.Truncate(time.Hour)) || !to.Equal(to.Truncate(time.Hour)) {
		return ErrInvalid
	}
	return nil
}

type Booking struct {
	RequestID string      `json:"request_id,omitempty"`
	Hours     []time.Time `json:"hours,omitempty"`
	Exclusive bool        `json:"exclusive,omitempty"`
	OrderID   string      `json:"order_id"`
	From      time.Time   `json:"from"`
	To        time.Time   `json:"to"`
	Slots     int         `json:"slots"`
}
type BookingHourConflict struct {
	Hour           time.Time `json:"hour"`
	CapacityParts  int       `json:"capacity_parts"`
	FreeParts      int       `json:"free_parts"`
	OwnedParts     int       `json:"owned_parts"`
	RequestedParts int       `json:"requested_parts"`
}
type BookingConflictError struct{ Hours []BookingHourConflict }

func (e *BookingConflictError) Error() string { return ErrConflict.Error() }
func (e *BookingConflictError) Unwrap() error { return ErrConflict }

type InventorySlot struct {
	Hour          time.Time `json:"hour"`
	CapacityParts int       `json:"capacity_parts"`
	Version       int       `json:"version"`
	Slot          int       `json:"slot"`
	OrderID       *string   `json:"order_id"`
	Name          *string   `json:"name"`
}
