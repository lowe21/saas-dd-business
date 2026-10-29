package geo

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterGeo(&Geo{})
}

type Geo struct{}
