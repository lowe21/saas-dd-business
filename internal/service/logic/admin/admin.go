package admin

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterAdmin(&Admin{})
}

type Admin struct{}
