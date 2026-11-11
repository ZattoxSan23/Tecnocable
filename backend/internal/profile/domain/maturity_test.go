package domain

import "testing"

func TestParseMaturityLevelAcceptsOnlyProductLevels(t *testing.T) {
	t.Parallel()

	for _, want := range []MaturityLevel{MaturityAll, Maturity7, Maturity13, Maturity16, Maturity18} {
		got, err := ParseMaturityLevel(int(want))
		if err != nil {
			t.Fatalf("ParseMaturityLevel(%d) returned error: %v", want, err)
		}
		if got != want {
			t.Fatalf("ParseMaturityLevel(%d) = %d, want %d", want, got, want)
		}
	}
}

func TestParseMaturityLevelRejectsValuesOutsideProductLevels(t *testing.T) {
	t.Parallel()

	for _, value := range []int{12, 1 << 16} {
		_, err := ParseMaturityLevel(value)
		if err == nil {
			t.Fatalf("ParseMaturityLevel(%d) accepted an invalid maturity level", value)
		}
	}
}

func TestDefaultMaturityForKidsIsSeven(t *testing.T) {
	t.Parallel()

	if got := DefaultMaturityFor("KIDS"); got != Maturity7 {
		t.Fatalf("got %d", got)
	}
}

func TestDefaultMaturityForAdultIsEighteen(t *testing.T) {
	t.Parallel()

	if got := DefaultMaturityFor("ADULT"); got != Maturity18 {
		t.Fatalf("got %d", got)
	}
}

func TestTeenIsAValidProfileTypeWithSixteenDefault(t *testing.T) {
	if !IsValidProfileType(ProfileTeen) {
		t.Fatal("TEEN must be a valid profile type")
	}
	if got := DefaultMaturityFor("TEEN"); got != Maturity16 {
		t.Fatalf("DefaultMaturityFor(TEEN) = %d, want %d", got, Maturity16)
	}
}
