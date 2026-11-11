package trailer

import "testing"

func TestParseYouTubeForms(t *testing.T) {
	for _, raw := range []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=30s", "https://youtu.be/dQw4w9WgXcQ", "https://youtube.com/embed/dQw4w9WgXcQ", "https://m.youtube.com/shorts/dQw4w9WgXcQ",
	} {
		got, err := Parse(raw)
		if err != nil || got.Provider != "YOUTUBE" || got.VideoID != "dQw4w9WgXcQ" || got.URL != "https://www.youtube.com/watch?v=dQw4w9WgXcQ" {
			t.Fatalf("%q: %+v %v", raw, got, err)
		}
		if got.LegacyURL() != nil {
			t.Fatalf("YouTube leaked to legacy: %q", raw)
		}
	}
}
func TestRejectUnsafeOrAmbiguous(t *testing.T) {
	for _, raw := range []string{
		"https://youtube.com.evil.test/watch?v=dQw4w9WgXcQ", "https://youtube.com/playlist?list=PLabc", "https://youtu.be/short", "https://youtube.com/watch?v=dQw4w9WgXcQ&v=aaaaaaaaaaa", "http://youtube.com/watch?v=dQw4w9WgXcQ", "https://user:pass@youtube.com/watch?v=dQw4w9WgXcQ", "https://example.com/video.mp4#fragment",
	} {
		if _, err := Parse(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}
func TestDirectSignedURL(t *testing.T) {
	raw := "https://cdn.example.test/movie%20trailer.m3u8?signature=abc%2F123&expires=123"
	got, err := Parse(raw)
	if err != nil || got.Provider != "DIRECT" || got.URL != raw || got.LegacyURL() == nil || *got.LegacyURL() != raw {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := Parse("https://cdn.example.test/page.html?file=trailer.mp4"); err == nil {
		t.Fatal("HTML accepted")
	}
}

func TestPreviewURLRequiresOwnedDirectStream(t *testing.T) {
	for _, raw := range []string{"https://cdn.example.test/preview.mp4", "https://cdn.example.test/preview.m3u8?token=abc"} {
		if got, err := PreviewURL(raw); err != nil || got != raw {
			t.Fatalf("preview %q: %q %v", raw, got, err)
		}
	}
	for _, raw := range []string{"https://youtu.be/dQw4w9WgXcQ", "http://cdn.example.test/preview.mp4", "https://cdn.example.test/page.html"} {
		if _, err := PreviewURL(raw); err == nil {
			t.Fatalf("accepted preview %q", raw)
		}
	}
}
