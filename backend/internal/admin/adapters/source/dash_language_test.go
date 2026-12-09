package source

import "testing"

func TestDASHLanguageUsesMP4Codes(t *testing.T) {
	for input, want := range map[string]string{"": "und", "und": "und", "eng": "eng", "spa": "spa", "ger": "ger", "fra": "fra", "en": "eng", "es": "spa", "en-US": "eng", "es-PE": "spa", "pt-BR": "por", "zh-Hant": "zho", "qu": "que", "ay": "aym"} {
		got, err := mp4Language(input)
		if err != nil || got != want {
			t.Errorf("%q = %q,%v; want %q", input, got, err, want)
		}
	}
	for _, input := range []string{"not-a-language", "zz", "zzz", "qaa", "x-private", "en-INVALID", "en-9999"} {
		if _, err := mp4Language(input); err == nil {
			t.Errorf("unknown/unmappable language accepted: %q", input)
		}
	}
}
