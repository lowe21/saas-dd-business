package notice

import (
	"saas-dd-business/internal/service"
)

func init() {
	service.RegisterNotice(&Notice{})
}

type Notice struct{}
