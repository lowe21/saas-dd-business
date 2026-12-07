package driver

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/socket"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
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

	if _, svcErr := service.Order().PendingAcceptNoticeByDriver(ctx, &dto.OrderPendingAcceptNoticeByDriverIn{
		DriverID: req.IdentityID,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &v1.SocketRes{}, nil
}
