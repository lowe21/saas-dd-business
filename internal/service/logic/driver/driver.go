package driver

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterDriver(&Driver{})
}

type Driver struct{}
