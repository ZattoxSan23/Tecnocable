package source

import "testing"

func TestValidationURLsPreferLocalMediaForLANPort8081(t *testing.T) {
	urls := validationURLs("http://192.168.1.108:8081/001-Felix-the-Cat-S01E01-The-Magic-Bag.mp4", map[string]string{"10.0.2.2": "host.docker.internal"})
	if len(urls) < 2 || urls[0] != "http://local-media:8081/001-Felix-the-Cat-S01E01-The-Magic-Bag.mp4" {
		t.Fatalf("urls=%q", urls)
	}
	if urls[len(urls)-1] != "http://192.168.1.108:8081/001-Felix-the-Cat-S01E01-The-Magic-Bag.mp4" {
		t.Fatalf("original missing: %q", urls)
	}
}
