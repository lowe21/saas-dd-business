package lbs

import (
	"context"

	"github.com/lowe21/lxv/pkg/factory"
)

type LBS interface {
	DirectionCycling(context.Context, *DirectionCyclingParam) (*DirectionCyclingResult, error)
	DirectionDriving(context.Context, *DirectionDrivingParam) (*DirectionDrivingResult, error)
	ParseCoordinates(context.Context, *ParseCoordinatesParam) (*ParseCoordinatesResult, error)
}

var lbsFactory = factory.New[LBS]()

func SetProvider[O any](provider factory.Provider[LBS, O]) {
	lbsFactory.SetProvider(provider)
}

func Instance(opts ...Option) (LBS, error) {
	options := new(*defaultOptions())
	options.overrides = make(map[string]any)

	for _, opt := range opts {
		if opt != nil {
			opt(options)
		}
	}

	return lbsFactory.Instance(options.ProviderName, options.overrides)
}
