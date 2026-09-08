package parental

import "context"

type DenyAll struct{}

func (DenyAll) HasValidGrant(context.Context, string, string) (bool, error) { return false, nil }
