package api

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterAPI(&API{})
}

type API struct{}
