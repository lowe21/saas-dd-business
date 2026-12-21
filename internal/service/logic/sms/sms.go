package sms

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterSMS(&SMS{})
}

type SMS struct{}
