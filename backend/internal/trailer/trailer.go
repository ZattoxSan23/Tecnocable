package trailer

import (
	"errors"
	"net/url"
	"path"
	"regexp"
	"strings"
)

var ErrInvalid = errors.New("invalid trailer URL")
var videoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

type Trailer struct {
	Provider string `json:"provider"`
	VideoID  string `json:"video_id,omitempty"`
	URL      string `json:"url"`
	Status   string `json:"status"`
}

func (t Trailer) LegacyURL() *string {
	if t.Provider != "DIRECT" {
		return nil
	}
	value := t.URL
	return &value
}

func Parse(raw string) (Trailer, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" || parsed.Opaque != "" || parsed.Port() != "" {
		return Trailer{}, ErrInvalid
	}
	host := strings.ToLower(parsed.Hostname())
	var id string
	switch host {
	case "youtube.com", "www.youtube.com", "m.youtube.com":
		parts := strings.Split(strings.Trim(parsed.EscapedPath(), "/"), "/")
		switch {
		case len(parts) == 1 && parts[0] == "watch":
			values := parsed.Query()["v"]
			if len(values) != 1 {
				return Trailer{}, ErrInvalid
			}
			id = values[0]
		case len(parts) == 2 && (parts[0] == "embed" || parts[0] == "shorts"):
			id = parts[1]
		default:
			return Trailer{}, ErrInvalid
		}
	case "youtu.be", "www.youtu.be":
		parts := strings.Split(strings.Trim(parsed.EscapedPath(), "/"), "/")
		if len(parts) != 1 {
			return Trailer{}, ErrInvalid
		}
		id = parts[0]
	default:
		if strings.Contains(host, "youtube") || strings.Contains(host, "youtu.be") {
			return Trailer{}, ErrInvalid
		}
		extension := strings.ToLower(path.Ext(parsed.Path))
		if extension != ".mp4" && extension != ".m3u8" {
			return Trailer{}, ErrInvalid
		}
		return Trailer{Provider: "DIRECT", URL: parsed.String(), Status: "UNCHECKED"}, nil
	}
	if !videoID.MatchString(id) {
		return Trailer{}, ErrInvalid
	}
	return Trailer{Provider: "YOUTUBE", VideoID: id, URL: "https://www.youtube.com/watch?v=" + id, Status: "UNCHECKED"}, nil
}

func FromStored(raw string) *Trailer {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parsed, err := Parse(raw)
	if err != nil {
		return nil
	}
	return &parsed
}

// PreviewURL accepts a separately licensed clip that Media3 can play in a TV card.
func PreviewURL(raw string) (string, error) {
	parsed, err := Parse(raw)
	if err != nil || parsed.Provider != "DIRECT" {
		return "", ErrInvalid
	}
	return parsed.URL, nil
}
