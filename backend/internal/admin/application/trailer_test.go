package application

import "testing"

func TestNormalizeTrailerURL(t *testing.T) {
	got, err := normalizeTrailerURL("https://youtu.be/dQw4w9WgXcQ?si=tracking")
	if err != nil || got != "https://www.youtube.com/watch?v=dQw4w9WgXcQ" {
		t.Fatalf("%q %v", got, err)
	}
	direct := "https://media.example.test/trailer.mp4?token=secret"
	got, err = normalizeTrailerURL(direct)
	if err != nil || got != direct {
		t.Fatalf("%q %v", got, err)
	}
	if _, err = normalizeTrailerURL("https://youtube.com.evil.test/watch?v=dQw4w9WgXcQ"); err == nil {
		t.Fatal("imitator accepted")
	}
}
