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
	RegionAdd(ctx context.Context, req *v1.RegionAddReq) (res *v1.RegionAddRes, err error)
	RegionEdit(ctx context.Context, req *v1.RegionEditReq) (res *v1.RegionEditRes, err error)
	RegionInfo(ctx context.Context, req *v1.RegionInfoReq) (res *v1.RegionInfoRes, err error)
	RegionList(ctx context.Context, req *v1.RegionListReq) (res *v1.RegionListRes, err error)
	RegionOption(ctx context.Context, req *v1.RegionOptionReq) (res *v1.RegionOptionRes, err error)
}
