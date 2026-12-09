package audience

import "time"

type State string

const (
	Playing    State = "PLAYING"
	Paused     State = "PAUSED"
	Buffering  State = "BUFFERING"
	Browsing   State = "BROWSING"
	Stopped    State = "STOPPED"
	Background State = "BACKGROUND"
)

func (s State) Valid() bool {
	switch s {
	case Playing, Paused, Buffering, Browsing, Stopped, Background:
		return true
	}
	return false
}
func (s State) Video() bool { return s == Playing || s == Paused || s == Buffering }

type Section string

const (
	Home     Section = "HOME"
	Movies   Section = "MOVIES"
	Series   Section = "SERIES"
	Channels Section = "CHANNELS"
	MyList   Section = "MY_LIST"
	Search   Section = "SEARCH"
)

func (s Section) Valid() bool {
	switch s {
	case Home, Movies, Series, Channels, MyList, Search:
		return true
	}
	return false
}

const PresenceTTL = 90 * time.Second
const HeartbeatInterval = 30 * time.Second

// CreditInterval uses only monotonic playback evidence, limited by server elapsed time.
func CreditInterval(previous, now time.Time, previousMono, currentMono int64, previousState, currentState State, foreground bool) time.Duration {
	if previousState != Playing || currentState != Playing || !foreground || currentMono <= previousMono || !now.After(previous) || now.Sub(previous) > PresenceTTL {
		return 0
	}
	elapsed := time.Duration(currentMono-previousMono) * time.Millisecond
	if wall := now.Sub(previous); elapsed > wall {
		elapsed = wall
	}
	if elapsed > PresenceTTL {
		elapsed = PresenceTTL
	}
	return elapsed
}

type Interval struct {
	Start, End time.Time
	Credit     time.Duration
}

func (i Interval) Duration() time.Duration { return i.End.Sub(i.Start) }

// UnionCredit serializes intervals by profile; callers lock the profile clock row.
func UnionCredit(start, end, lastEnd time.Time) Interval {
	if start.Before(lastEnd) {
		start = lastEnd
	}
	if !end.After(start) {
		return Interval{Start: end, End: end}
	}
	return Interval{Start: start, End: end, Credit: end.Sub(start)}
}

func SplitHours(start, end time.Time) []Interval {
	var result []Interval
	for start.Before(end) {
		next := start.Truncate(time.Hour).Add(time.Hour)
		if next.After(end) {
			next = end
		}
		result = append(result, Interval{Start: start, End: next, Credit: next.Sub(start)})
		start = next
	}
	return result
}
