package domain

import (
	"errors"
)

var ErrInvalidMaturityLevel = errors.New("invalid maturity level")

type MaturityLevel int16

type ProfileType string

const (
	ProfileAdult ProfileType = "ADULT"
	ProfileTeen  ProfileType = "TEEN"
	ProfileKids  ProfileType = "KIDS"
)

const (
	MaturityAll MaturityLevel = 0
	Maturity7   MaturityLevel = 7
	Maturity13  MaturityLevel = 13
	Maturity16  MaturityLevel = 16
	Maturity18  MaturityLevel = 18
)

func ParseMaturityLevel(value int) (MaturityLevel, error) {
	switch value {
	case int(MaturityAll), int(Maturity7), int(Maturity13), int(Maturity16), int(Maturity18):
		return MaturityLevel(value), nil
	default:
		return 0, ErrInvalidMaturityLevel
	}
}

func DefaultMaturityFor[T ~string](profileType T) MaturityLevel {
	if profileType == T("KIDS") {
		return Maturity7
	}
	if profileType == T("TEEN") {
		return Maturity16
	}
	return Maturity18
}
