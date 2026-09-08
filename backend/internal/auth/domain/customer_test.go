package domain

import "testing"

func TestCustomerSnapshotIsActiveOnlyForActiveService(t *testing.T) {
	active := CustomerSnapshot{Status: CustomerActive}
	suspended := CustomerSnapshot{Status: CustomerSuspended}

	if !active.IsActive() {
		t.Fatal("active customer must be active")
	}
	if suspended.IsActive() {
		t.Fatal("suspended customer must not be active")
	}
}

func TestPlanSnapshotRejectsNonPositiveStreamLimit(t *testing.T) {
	if _, err := NewPlanSnapshot("basic", "Básico", 0); err == nil {
		t.Fatal("NewPlanSnapshot() error = nil, want invalid stream limit")
	}
}
