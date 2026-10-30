package lbs

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterLBS(&LBS{})
}

type LBS struct{}
