package domain

import (
	"errors"
	"regexp"
	"unicode/utf8"
)

var ErrInvalidTemplate = errors.New("invalid profile template")

type ParentalSettings struct {
	CustomerRef         string
	PINConfigured       bool
	AdultContentEnabled bool
	LockAdultProfile    bool
}

type ProfileTemplate struct {
	ID            string
	Slug          string
	Name          string
	AvatarKey     string
	Type          ProfileType
	MaturityLevel MaturityLevel
	DisplayOrder  int
	Enabled       bool
}

var templateSlug = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)

func NewProfileTemplate(id, slug, name string, kind ProfileType, maturity MaturityLevel, avatar string, order int, enabled bool) (ProfileTemplate, error) {
	if !validProfileTemplate(slug, name, kind, maturity, avatar) {
		return ProfileTemplate{}, ErrInvalidTemplate
	}
	return ProfileTemplate{
		ID: id, Slug: slug, Name: name, Type: kind, MaturityLevel: maturity,
		AvatarKey: avatar, DisplayOrder: order, Enabled: enabled,
	}, nil
}

func IsValidProfileType(kind ProfileType) bool {
	return kind == ProfileAdult || kind == ProfileTeen || kind == ProfileKids
}

func IsValidAvatarKey(avatar string) bool {
	switch avatar {
	case "cyan", "blue", "violet", "orange", "green":
		return true
	default:
		return false
	}
}

func validProfileTemplate(slug, name string, kind ProfileType, maturity MaturityLevel, avatar string) bool {
	if !templateSlug.MatchString(slug) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 40 {
		return false
	}
	if !IsValidProfileType(kind) || !IsValidAvatarKey(avatar) {
		return false
	}
	if _, err := ParseMaturityLevel(int(maturity)); err != nil {
		return false
	}
	return kind == ProfileAdult || maturity < Maturity18
}
