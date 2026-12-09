package domain

import (
	"errors"

	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrCustomerNotFound   = errors.New("customer not found")
)

type CustomerStatus string

const (
	CustomerActive    CustomerStatus = "ACTIVE"
	CustomerSuspended CustomerStatus = "SUSPENDED"
	CustomerCancelled CustomerStatus = "CANCELLED"
	CustomerExpired   CustomerStatus = "EXPIRED"
)

type PlanSnapshot struct {
	Code                 string
	Name                 string
	MaxConcurrentStreams int
}

func NewPlanSnapshot(code, name string, maxConcurrentStreams int) (PlanSnapshot, error) {
	if maxConcurrentStreams < 1 {
		return PlanSnapshot{}, errors.New("max concurrent streams must be positive")
	}
	return PlanSnapshot{Code: code, Name: name, MaxConcurrentStreams: maxConcurrentStreams}, nil
}

type CustomerSnapshot struct {
	CredentialVersion int64
	CustomerRef       string
	DisplayName       string
	Status            CustomerStatus
	Plan              PlanSnapshot
}

func (customer CustomerSnapshot) IsActive() bool {
	return customer.Status == CustomerActive
}

type ProfileType = profiledomain.ProfileType

const (
	ProfileAdult ProfileType = profiledomain.ProfileAdult
	ProfileKids  ProfileType = profiledomain.ProfileKids
)

type Profile struct {
	ID                 string
	CustomerRef        string
	Name               string
	Type               ProfileType
	AvatarKey          string
	Principal          bool
	HasProfilePIN      bool
	AdultPINConfigured bool
	MaturityLevel      profiledomain.MaturityLevel
}
