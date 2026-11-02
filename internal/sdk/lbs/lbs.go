package lbs

import (
	"context"

	"github.com/lowe21/lxv/pkg/factory"
)

type LBS interface {
	DirectionCycling(context.Context, *DirectionCyclingReq) (*DirectionCyclingRes, error)
	DirectionDriving(context.Context, *DirectionDrivingReq) (*DirectionDrivingRes, error)
	ParseCoordinates(context.Context, *ParseCoordinatesReq) (*ParseCoordinatesRes, error)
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
