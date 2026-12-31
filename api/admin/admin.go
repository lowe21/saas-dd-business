// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
)

type IAdminV1 interface {
	ConfigAdd(ctx context.Context, req *v1.ConfigAddReq) (res *v1.ConfigAddRes, err error)
	ConfigEdit(ctx context.Context, req *v1.ConfigEditReq) (res *v1.ConfigEditRes, err error)
	ConfigInfo(ctx context.Context, req *v1.ConfigInfoReq) (res *v1.ConfigInfoRes, err error)
	ConfigList(ctx context.Context, req *v1.ConfigListReq) (res *v1.ConfigListRes, err error)
	DriverAccountInfo(ctx context.Context, req *v1.DriverAccountInfoReq) (res *v1.DriverAccountInfoRes, err error)
	DriverAccountLogList(ctx context.Context, req *v1.DriverAccountLogListReq) (res *v1.DriverAccountLogListRes, err error)
	DriverApplicationInfo(ctx context.Context, req *v1.DriverApplicationInfoReq) (res *v1.DriverApplicationInfoRes, err error)
	DriverApplicationList(ctx context.Context, req *v1.DriverApplicationListReq) (res *v1.DriverApplicationListRes, err error)
	DriverApplicationLogList(ctx context.Context, req *v1.DriverApplicationLogListReq) (res *v1.DriverApplicationLogListRes, err error)
	DriverApplicationReview(ctx context.Context, req *v1.DriverApplicationReviewReq) (res *v1.DriverApplicationReviewRes, err error)
	DriverDocumentInfo(ctx context.Context, req *v1.DriverDocumentInfoReq) (res *v1.DriverDocumentInfoRes, err error)
	DriverEmploymentSignupInfo(ctx context.Context, req *v1.DriverEmploymentSignupInfoReq) (res *v1.DriverEmploymentSignupInfoRes, err error)
	DriverEmploymentSignupLogList(ctx context.Context, req *v1.DriverEmploymentSignupLogListReq) (res *v1.DriverEmploymentSignupLogListRes, err error)
	DriverInfo(ctx context.Context, req *v1.DriverInfoReq) (res *v1.DriverInfoRes, err error)
	DriverList(ctx context.Context, req *v1.DriverListReq) (res *v1.DriverListRes, err error)
	FileURL(ctx context.Context, req *v1.FileURLReq) (res *v1.FileURLRes, err error)
	OrderBillingInfo(ctx context.Context, req *v1.OrderBillingInfoReq) (res *v1.OrderBillingInfoRes, err error)
	OrderCommissionInfo(ctx context.Context, req *v1.OrderCommissionInfoReq) (res *v1.OrderCommissionInfoRes, err error)
	OrderCreate(ctx context.Context, req *v1.OrderCreateReq) (res *v1.OrderCreateRes, err error)
	OrderEstimateInfo(ctx context.Context, req *v1.OrderEstimateInfoReq) (res *v1.OrderEstimateInfoRes, err error)
	OrderInfo(ctx context.Context, req *v1.OrderInfoReq) (res *v1.OrderInfoRes, err error)
	OrderList(ctx context.Context, req *v1.OrderListReq) (res *v1.OrderListRes, err error)
	OrderLogList(ctx context.Context, req *v1.OrderLogListReq) (res *v1.OrderLogListRes, err error)
	OrderModeOption(ctx context.Context, req *v1.OrderModeOptionReq) (res *v1.OrderModeOptionRes, err error)
	OrderPhotoInfo(ctx context.Context, req *v1.OrderPhotoInfoReq) (res *v1.OrderPhotoInfoRes, err error)
	OrderRecordingList(ctx context.Context, req *v1.OrderRecordingListReq) (res *v1.OrderRecordingListRes, err error)
	OrderTrackList(ctx context.Context, req *v1.OrderTrackListReq) (res *v1.OrderTrackListRes, err error)
	RegionOption(ctx context.Context, req *v1.RegionOptionReq) (res *v1.RegionOptionRes, err error)
}
