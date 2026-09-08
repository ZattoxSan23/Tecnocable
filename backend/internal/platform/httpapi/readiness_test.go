package httpapi

import (
	"context"
	"errors"
	"testing"
)

type dependencyProbeStub struct {
	err error
}

func (stub dependencyProbeStub) Ping(context.Context) error { return stub.err }

func TestCompositeReadinessReportsFirstUnavailableDependency(t *testing.T) {
	checker := NewCompositeReadiness(
		dependencyProbeStub{},
		dependencyProbeStub{err: errors.New("redis unavailable")},
	)

	err := checker.Ready()
	if err == nil || err.Error() != "redis unavailable" {
		t.Fatalf("Ready() error = %v, want redis unavailable", err)
	}
}

func TestCompositeReadinessIsReadyWhenEveryDependencyResponds(t *testing.T) {
	checker := NewCompositeReadiness(dependencyProbeStub{}, dependencyProbeStub{})

	if err := checker.Ready(); err != nil {
		t.Fatalf("Ready() error = %v", err)
	}
}
