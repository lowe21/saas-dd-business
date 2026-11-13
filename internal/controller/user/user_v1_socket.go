package user

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/socket"

	"saas-dd-business/api/user/v1"
)

func (c *ControllerV1) Socket(ctx context.Context, req *v1.SocketReq) (res *v1.SocketRes, err error) {
	request := ghttp.RequestFromCtx(ctx)
	if request == nil {
		err = errcode.ErrInvalidRequest
		return
	}

	if err = socket.Connect(request, req.IdentityID, req.IdentityType); err != nil {
		return
	}

	if request.Response.IsHijacked() {
		request.ExitAll()
	}

	return &v1.SocketRes{}, nil
}
