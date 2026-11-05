package order

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterOrder(&Order{})
}

type Order struct{}
