package main

import (
	"errors"
	"testing"
)

func TestRunRequiresDatabaseURL(t *testing.T) {
	called := false
	err := run(func(string) string { return "" }, func(string, string) error { called = true; return nil })
	if err == nil || called {
		t.Fatalf("missing URL must fail before migration: err=%v called=%v", err, called)
	}
}

func TestRunUsesDefaultMigrationDirectory(t *testing.T) {
	var url, directory string
	err := run(func(name string) string {
		if name == "DATABASE_URL" {
			return "postgres://example"
		}
		return ""
	}, func(gotURL, gotDirectory string) error { url, directory = gotURL, gotDirectory; return nil })
	if err != nil || url != "postgres://example" || directory != "migrations" {
		t.Fatalf("run: err=%v url=%q directory=%q", err, url, directory)
	}
}

func TestRunReturnsMigrationFailure(t *testing.T) {
	want := errors.New("database unavailable")
	err := run(func(name string) string {
		if name == "DATABASE_URL" {
			return "postgres://example"
		}
		return "custom"
	}, func(_, directory string) error {
		if directory != "custom" {
			t.Fatalf("directory %q", directory)
		}
		return want
	})
	if !errors.Is(err, want) {
		t.Fatalf("error = %v", err)
	}
}
