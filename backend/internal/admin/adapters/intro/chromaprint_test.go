package intro

import "testing"

func TestRewriteSourceHostForDockerDevelopment(t *testing.T) {
	got, err := rewriteSourceHost("http://10.0.2.2:8081/episode.mp4", map[string]string{"10.0.2.2": "host.docker.internal"})
	if err != nil || got != "http://host.docker.internal:8081/episode.mp4" {
		t.Fatalf("rewriteSourceHost()=%q,%v", got, err)
	}
}

func TestFFmpegAudioArgsUseNetworkUserAgentAndBoundDuration(t *testing.T) {
	args := ffmpegAudioArgs("https://tv.example/episode.m3u8", "/tmp/audio.wav", 600)
	want := []string{"-user_agent", introUserAgent, "-t", "600", "-ac", "1", "-ar", "11025"}
	for _, value := range want {
		if !contains(args, value) {
			t.Fatalf("ffmpegAudioArgs()=%v, missing %q", args, value)
		}
	}
}

func TestParseFPCalcRawJSON(t *testing.T) {
	fingerprint, err := parseFPCalcRawJSON("episode-1", []byte(`{"duration": 120.0, "fingerprint": [1,2,4294967295]}`), 600)
	if err != nil {
		t.Fatal(err)
	}
	if fingerprint.EpisodeID != "episode-1" || len(fingerprint.Values) != 3 || fingerprint.Values[2] != ^uint32(0) || fingerprint.SecondsPerFingerprint != 40 {
		t.Fatalf("parseFPCalcRawJSON()=%#v", fingerprint)
	}
}

func TestParseFPCalcUsesAnalysisLimitForLongEpisode(t *testing.T) {
	fingerprint, err := parseFPCalcRawJSON("episode-1", []byte(`{"duration": 3600.0, "fingerprint": [1,2,3]}`), 600)
	if err != nil {
		t.Fatal(err)
	}
	if fingerprint.SecondsPerFingerprint != 200 {
		t.Fatalf("SecondsPerFingerprint=%v, want 200", fingerprint.SecondsPerFingerprint)
	}
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
