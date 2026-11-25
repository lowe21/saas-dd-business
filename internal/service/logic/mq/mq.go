package mq

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterMQ(&MQ{})
}

type MQ struct{}
