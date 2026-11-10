// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"saas-dd-business/api/user/v1"
)

type IUserV1 interface {
	OrderCancel(ctx context.Context, req *v1.OrderCancelReq) (res *v1.OrderCancelRes, err error)
	OrderCancelInfo(ctx context.Context, req *v1.OrderCancelInfoReq) (res *v1.OrderCancelInfoRes, err error)
	OrderCreate(ctx context.Context, req *v1.OrderCreateReq) (res *v1.OrderCreateRes, err error)
}
