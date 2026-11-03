package billing

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterBilling(&Billing{})
}

type Billing struct{}
