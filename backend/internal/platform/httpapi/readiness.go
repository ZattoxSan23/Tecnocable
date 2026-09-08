package httpapi

import (
	"context"
	"time"
)

type DependencyProbe interface {
	Ping(context.Context) error
}

type CompositeReadiness struct {
	probes []DependencyProbe
}

func NewCompositeReadiness(probes ...DependencyProbe) CompositeReadiness {
	return CompositeReadiness{probes: probes}
}

func (readiness CompositeReadiness) Ready() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for _, probe := range readiness.probes {
		if err := probe.Ping(ctx); err != nil {
			return err
		}
	}
	return nil
}
