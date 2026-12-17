// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
)

type IAdminV1 interface {
	DriverApplicationInfo(ctx context.Context, req *v1.DriverApplicationInfoReq) (res *v1.DriverApplicationInfoRes, err error)
	DriverApplicationList(ctx context.Context, req *v1.DriverApplicationListReq) (res *v1.DriverApplicationListRes, err error)
	DriverApplicationReview(ctx context.Context, req *v1.DriverApplicationReviewReq) (res *v1.DriverApplicationReviewRes, err error)
}
