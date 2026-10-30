package region

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterRegion(&Region{})
}

type Region struct{}
