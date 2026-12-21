// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package public

import (
	"context"

	"saas-dd-business/api/public/v1"
)

type IPublicV1 interface {
	AdminPasswordLogin(ctx context.Context, req *v1.AdminPasswordLoginReq) (res *v1.AdminPasswordLoginRes, err error)
	AdminSMSCode(ctx context.Context, req *v1.AdminSMSCodeReq) (res *v1.AdminSMSCodeRes, err error)
	AdminSMSLogin(ctx context.Context, req *v1.AdminSMSLoginReq) (res *v1.AdminSMSLoginRes, err error)
	DriverWechatLogin(ctx context.Context, req *v1.DriverWechatLoginReq) (res *v1.DriverWechatLoginRes, err error)
	NearbyDriver(ctx context.Context, req *v1.NearbyDriverReq) (res *v1.NearbyDriverRes, err error)
	OrderEstimate(ctx context.Context, req *v1.OrderEstimateReq) (res *v1.OrderEstimateRes, err error)
	UserWechatLogin(ctx context.Context, req *v1.UserWechatLoginReq) (res *v1.UserWechatLoginRes, err error)
}
