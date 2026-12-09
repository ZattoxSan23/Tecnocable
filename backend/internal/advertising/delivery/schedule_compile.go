package delivery

import (
	"fmt"
	"sort"
	"time"
)

type ScheduleWindow struct {
	Start int `json:"start"`
	End   int `json:"end"`
}
type ScheduleDraftV2 struct {
	Version    int              `json:"version"`
	Timezone   string           `json:"timezone"`
	FirstDate  string           `json:"first_date"`
	LastDate   string           `json:"last_date"`
	Days       []int            `json:"days"`
	Windows    []ScheduleWindow `json:"windows"`
	Exceptions []string         `json:"exceptions"`
}
type CompiledSchedule struct {
	StartsAt     time.Time       `json:"starts_at"`
	EndsAt       time.Time       `json:"ends_at"`
	AllowedHours []time.Time     `json:"allowed_hours"`
	ScheduleRule ScheduleDraftV2 `json:"schedule_rule"`
}

func CompileSaleSchedule(d ScheduleDraftV2) (CompiledSchedule, error) {
	out := CompiledSchedule{ScheduleRule: d}
	invalid := func(message string) (CompiledSchedule, error) { return out, fmt.Errorf("%w: %s", ErrInvalid, message) }
	if d.Version != 2 || d.Timezone != "America/Lima" {
		return invalid("Revisa la versión y la zona horaria del horario")
	}
	loc, err := time.LoadLocation(d.Timezone)
	if err != nil {
		return out, err
	}
	first, err := time.ParseInLocation("2006-01-02", d.FirstDate, loc)
	if err != nil {
		return invalid("La fecha inicial no es válida")
	}
	last, err := time.ParseInLocation("2006-01-02", d.LastDate, loc)
	if err != nil || last.Before(first) || last.Sub(first) >= 366*24*time.Hour {
		return invalid("Elige un periodo de 1 a 366 días")
	}
	days := map[int]bool{}
	for _, day := range d.Days {
		if day < 0 || day > 6 || days[day] {
			return invalid("Revisa los días de la semana")
		}
		days[day] = true
	}
	if len(days) == 0 || len(d.Windows) == 0 || len(d.Windows) > 12 {
		return invalid("Elige al menos un día y de 1 a 12 franjas")
	}
	for _, w := range d.Windows {
		if w.Start < 0 || w.Start > 23 || w.End < 1 || w.End > 24 || w.Start == w.End {
			return invalid("La franja necesita un inicio y un fin distintos")
		}
	}
	excluded := map[string]bool{}
	for _, date := range d.Exceptions {
		if _, err = time.Parse("2006-01-02", date); err != nil {
			return invalid("Una fecha excluida no es válida")
		}
		excluded[date] = true
	}
	unique := map[int64]time.Time{}
	for day := first; !day.After(last); day = day.AddDate(0, 0, 1) {
		if !days[int(day.Weekday())] {
			continue
		}
		for _, w := range d.Windows {
			end := w.End
			if end < w.Start {
				end += 24
			}
			for h := w.Start; h < end; h++ {
				at := day.Add(time.Duration(h) * time.Hour)
				if !excluded[at.Format("2006-01-02")] {
					unique[at.Unix()] = at.UTC()
				}
			}
		}
	}
	if len(unique) == 0 {
		return invalid("No hay horas seleccionadas. Revisa días, franjas y fechas excluidas")
	}
	if len(unique) > 8784 {
		return invalid("La selección supera 8784 horas")
	}
	for _, hour := range unique {
		out.AllowedHours = append(out.AllowedHours, hour)
	}
	sort.Slice(out.AllowedHours, func(i, j int) bool { return out.AllowedHours[i].Before(out.AllowedHours[j]) })
	out.StartsAt = out.AllowedHours[0]
	out.EndsAt = out.AllowedHours[len(out.AllowedHours)-1].Add(time.Hour)
	if out.EndsAt.Sub(out.StartsAt) > 366*24*time.Hour {
		return invalid("El horario efectivo supera 366 días")
	}
	return out, nil
}
