package main

import "testing"

func TestStartupMigrationSkipsWhenJobAlreadyRan(t *testing.T) {
	called := false
	if err := runStartupMigration("job", func() error { called = true; return nil }); err != nil || called {
		t.Fatalf("job mode must not migrate again: err=%v called=%v", err, called)
	}
}

func TestStartupMigrationKeepsStandaloneBehavior(t *testing.T) {
	called := false
	if err := runStartupMigration("", func() error { called = true; return nil }); err != nil || !called {
		t.Fatalf("standalone API must migrate: err=%v called=%v", err, called)
	}
}
