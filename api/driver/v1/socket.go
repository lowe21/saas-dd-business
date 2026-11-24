package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	SocketReq struct {
		g.Meta `method:"get" path:"/socket" auth:"true" security:"jwt" tags:"司机" summary:"连接socket"`
		*jwt.Payload
	}
	SocketRes struct{}
)
