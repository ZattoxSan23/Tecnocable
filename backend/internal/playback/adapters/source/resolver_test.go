package source

import "testing"

func TestURLPolicyAllowsOnlyExplicitDevelopmentHTTPHost(t *testing.T) {
	development := URLPolicy{AllowHTTPHosts: []string{"10.0.2.2"}}
	if !development.Allows("http://10.0.2.2:8081/cortometraje.mp4") {
		t.Fatal("development policy should allow the Android emulator host")
	}
	if development.Allows("http://localhost/video.mp4") {
		t.Fatal("development policy allowed localhost")
	}
	lan := URLPolicy{AllowPrivateHTTP: true}
	if !lan.Allows("http://192.168.1.108:8081/Felix.mp4") {
		t.Fatal("development policy should allow LAN HTTP when AllowPrivateHTTP is set")
	}
	if !(URLPolicy{}).Allows("https://cdn.example/video.m3u8") {
		t.Fatal("production policy should allow HTTPS")
	}
	if (URLPolicy{}).Allows("http://10.0.2.2/video.mp4") {
		t.Fatal("production policy allowed HTTP")
	}
}

func TestURLPolicyPublishesPrivateLocalMediaThroughConfiguredLANAddress(t *testing.T) {
	policy := URLPolicy{LocalMediaPublicBaseURL: "http://192.168.0.105:8081"}

	got := policy.PublicURL("http://192.168.1.108:8081/series/MRLNAS02E01.mp4?quality=source")
	want := "http://192.168.0.105:8081/series/MRLNAS02E01.mp4?quality=source"
	if got != want {
		t.Fatalf("public URL = %q, want %q", got, want)
	}
}
