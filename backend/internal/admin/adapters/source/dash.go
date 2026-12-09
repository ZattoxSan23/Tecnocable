package source

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	languagecode "golang.org/x/text/language"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type dashTemplate struct {
	Timescale      int64       `xml:"timescale,attr"`
	Initialization string      `xml:"initialization,attr"`
	Media          string      `xml:"media,attr"`
	Start          int         `xml:"startNumber,attr"`
	Timeline       []dashPoint `xml:"SegmentTimeline>S"`
}
type dashPoint struct {
	T int64 `xml:"t,attr"`
	D int64 `xml:"d,attr"`
	R int   `xml:"r,attr"`
}
type dashRole struct {
	Scheme string `xml:"schemeIdUri,attr"`
	Value  string `xml:"value,attr"`
}
type dashRepresentation struct {
	Language      string        `xml:"lang,attr"`
	Roles         []dashRole    `xml:"Role"`
	Accessibility []dashRole    `xml:"Accessibility"`
	ID            string        `xml:"id,attr"`
	Mime          string        `xml:"mimeType,attr"`
	Codecs        string        `xml:"codecs,attr"`
	Bandwidth     int           `xml:"bandwidth,attr"`
	Template      *dashTemplate `xml:"SegmentTemplate"`
	Base          string        `xml:"BaseURL"`
}

func (d *vodDownload) dash(data []byte, base *url.URL, depth int) ([]byte, error) {
	if bytes.Contains(data, []byte("ContentProtection")) || bytes.Contains(data, []byte("xlink:")) {
		return nil, errors.New("DRM_OR_EXTERNAL_DASH_UNSUPPORTED")
	}
	var mpd struct {
		Type     string `xml:"type,attr"`
		Duration string `xml:"mediaPresentationDuration,attr"`
		Base     string `xml:"BaseURL"`
		Periods  []struct {
			Base string `xml:"BaseURL"`
			Sets []struct {
				Language      string               `xml:"lang,attr"`
				Roles         []dashRole           `xml:"Role"`
				Accessibility []dashRole           `xml:"Accessibility"`
				Mime          string               `xml:"mimeType,attr"`
				Base          string               `xml:"BaseURL"`
				Template      *dashTemplate        `xml:"SegmentTemplate"`
				Reps          []dashRepresentation `xml:"Representation"`
			} `xml:"AdaptationSet"`
		} `xml:"Period"`
	}
	if xml.Unmarshal(data, &mpd) != nil || mpd.Type != "static" || len(mpd.Periods) != 1 {
		return nil, errors.New("DASH_STATIC_SINGLE_PERIOD_REQUIRED")
	}
	if mpd.Base != "" || mpd.Periods[0].Base != "" {
		return nil, errors.New("DASH_BASEURL_UNSUPPORTED")
	}
	var out strings.Builder
	escape := func(s string) string { var b bytes.Buffer; _ = xml.EscapeText(&b, []byte(s)); return b.String() }
	fmt.Fprintf(&out, `<MPD xmlns="urn:mpeg:dash:schema:mpd:2011" profiles="urn:mpeg:dash:profile:isoff-on-demand:2011" type="static" mediaPresentationDuration="%s" minBufferTime="PT1S"><Period>`, escape(mpd.Duration))
	count := 0
	for _, set := range mpd.Periods[0].Sets {
		if set.Base != "" {
			return nil, errors.New("DASH_BASEURL_UNSUPPORTED")
		}
		if len(set.Roles) > 0 || len(set.Accessibility) > 0 {
			return nil, errors.New("DASH_ROLE_REQUIRES_EXPLICIT_MAPPING")
		}
		for _, rep := range set.Reps {
			if len(rep.Roles) > 0 || len(rep.Accessibility) > 0 {
				return nil, errors.New("DASH_ROLE_REQUIRES_EXPLICIT_MAPPING")
			}
			language := rep.Language
			if language == "" {
				language = set.Language
			}
			normalized, err := mp4Language(language)
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&out, `<AdaptationSet lang="%s">`, escape(normalized))
			if rep.Base != "" {
				return nil, errors.New("DASH_BASEURL_UNSUPPORTED")
			}
			template := rep.Template
			if template == nil {
				template = set.Template
			}
			if template == nil || len(template.Timeline) == 0 || template.Initialization == "" || template.Media == "" {
				return nil, errors.New("DASH_TIMELINE_TEMPLATE_REQUIRED")
			}
			initialization, err := expandDASH(template.Initialization, rep, template.Start, 0)
			if err != nil {
				return nil, err
			}
			local, err := d.reference(base, initialization, depth)
			if err != nil {
				return nil, err
			}
			mime := rep.Mime
			if mime == "" {
				mime = set.Mime
			}
			fmt.Fprintf(&out, `<Representation id="%s" mimeType="%s" codecs="%s" bandwidth="%d"><SegmentList timescale="%d"><Initialization sourceURL="%s"/><SegmentTimeline>`, escape(rep.ID), escape(mime), escape(rep.Codecs), rep.Bandwidth, max(1, template.Timescale), escape(local))
			number := max(1, template.Start)
			timestamp := int64(0)
			var segments []string
			for _, point := range template.Timeline {
				if point.R < 0 || point.R > 4096 || point.D <= 0 {
					return nil, errors.New("DASH_TIMELINE_UNSUPPORTED")
				}
				if point.T > 0 {
					timestamp = point.T
				}
				for repeat := 0; repeat <= point.R; repeat++ {
					count++
					if count > 4096 {
						return nil, errors.New("MANIFEST_COMPLEXITY_LIMIT")
					}
					ref, err := expandDASH(template.Media, rep, number, timestamp)
					if err != nil {
						return nil, err
					}
					local, err := d.reference(base, ref, depth)
					if err != nil {
						return nil, err
					}
					segments = append(segments, local)
					fmt.Fprintf(&out, `<S t="%d" d="%d"/>`, timestamp, point.D)
					number++
					timestamp += point.D
				}
			}
			out.WriteString("</SegmentTimeline>")
			for _, segment := range segments {
				fmt.Fprintf(&out, `<SegmentURL media="%s"/>`, escape(segment))
			}
			out.WriteString("</SegmentList></Representation></AdaptationSet>")
		}
	}
	out.WriteString("</Period></MPD>")
	if count == 0 {
		return nil, errors.New("DASH_SEGMENTS_MISSING")
	}
	return []byte(out.String()), nil
}

var dashNumber = regexp.MustCompile(`\$Number%0([1-9])d\$`)

func expandDASH(pattern string, rep dashRepresentation, number int, timestamp int64) (string, error) {
	value := strings.ReplaceAll(pattern, "$RepresentationID$", rep.ID)
	value = strings.ReplaceAll(value, "$Bandwidth$", strconv.Itoa(rep.Bandwidth))
	value = strings.ReplaceAll(value, "$Time$", strconv.FormatInt(timestamp, 10))
	value = strings.ReplaceAll(value, "$Number$", strconv.Itoa(number))
	value = dashNumber.ReplaceAllStringFunc(value, func(token string) string {
		m := dashNumber.FindStringSubmatch(token)
		width, _ := strconv.Atoi(m[1])
		return fmt.Sprintf("%0*d", width, number)
	})
	if strings.Contains(value, "$") {
		return "", errors.New("DASH_TEMPLATE_UNSUPPORTED")
	}
	return value, nil
}

// MP4 packs a three-letter language code, unlike MPD's BCP47 attribute.
// Do not infer a language for unknown/private tags or silently turn them into und.
// Script/region subtags are validated; MP4's base-language field cannot hold them.
func mp4Language(raw string) (string, error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return "und", nil
	}
	tag, err := languagecode.Parse(raw)
	if err != nil || len(tag.Extensions()) > 0 || len(tag.Variants()) > 0 {
		return "", errors.New("DASH_LANGUAGE_UNMAPPABLE")
	}
	primary := strings.Split(raw, "-")[0]
	base, err := languagecode.ParseBase(primary)
	if err != nil || (primary >= "qaa" && primary <= "qtz") {
		return "", errors.New("DASH_LANGUAGE_UNMAPPABLE")
	}
	code := base.ISO3()
	if len(code) != 3 || (code == "und" && primary != "und") {
		return "", errors.New("DASH_LANGUAGE_UNMAPPABLE")
	}
	if len(primary) == 3 {
		return primary, nil
	} // preserve recognized ISO639 three-letter inputs
	return code, nil
}
