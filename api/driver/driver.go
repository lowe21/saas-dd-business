// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
)

type IDriverV1 interface {
	AccountInfo(ctx context.Context, req *v1.AccountInfoReq) (res *v1.AccountInfoRes, err error)
	AccountLogList(ctx context.Context, req *v1.AccountLogListReq) (res *v1.AccountLogListRes, err error)
	ApplicationDetails(ctx context.Context, req *v1.ApplicationDetailsReq) (res *v1.ApplicationDetailsRes, err error)
	ApplicationSubmit(ctx context.Context, req *v1.ApplicationSubmitReq) (res *v1.ApplicationSubmitRes, err error)
	BasicInfo(ctx context.Context, req *v1.BasicInfoReq) (res *v1.BasicInfoRes, err error)
	EmploymentList(ctx context.Context, req *v1.EmploymentListReq) (res *v1.EmploymentListRes, err error)
	EmploymentSignup(ctx context.Context, req *v1.EmploymentSignupReq) (res *v1.EmploymentSignupRes, err error)
	EmploymentSignupInfo(ctx context.Context, req *v1.EmploymentSignupInfoReq) (res *v1.EmploymentSignupInfoRes, err error)
	EmploymentSignupLogList(ctx context.Context, req *v1.EmploymentSignupLogListReq) (res *v1.EmploymentSignupLogListRes, err error)
	FileUpload(ctx context.Context, req *v1.FileUploadReq) (res *v1.FileUploadRes, err error)
	FileURL(ctx context.Context, req *v1.FileURLReq) (res *v1.FileURLRes, err error)
	ListeningChange(ctx context.Context, req *v1.ListeningChangeReq) (res *v1.ListeningChangeRes, err error)
	LocationReport(ctx context.Context, req *v1.LocationReportReq) (res *v1.LocationReportRes, err error)
	OrderAccept(ctx context.Context, req *v1.OrderAcceptReq) (res *v1.OrderAcceptRes, err error)
	OrderArrivedDestination(ctx context.Context, req *v1.OrderArrivedDestinationReq) (res *v1.OrderArrivedDestinationRes, err error)
	OrderArrivedOrigin(ctx context.Context, req *v1.OrderArrivedOriginReq) (res *v1.OrderArrivedOriginRes, err error)
	OrderBillingInfo(ctx context.Context, req *v1.OrderBillingInfoReq) (res *v1.OrderBillingInfoRes, err error)
	OrderCancel(ctx context.Context, req *v1.OrderCancelReq) (res *v1.OrderCancelRes, err error)
	OrderCancelInfo(ctx context.Context, req *v1.OrderCancelInfoReq) (res *v1.OrderCancelInfoRes, err error)
	OrderConfirmFee(ctx context.Context, req *v1.OrderConfirmFeeReq) (res *v1.OrderConfirmFeeRes, err error)
	OrderDriving(ctx context.Context, req *v1.OrderDrivingReq) (res *v1.OrderDrivingRes, err error)
	OrderGoingOrigin(ctx context.Context, req *v1.OrderGoingOriginReq) (res *v1.OrderGoingOriginRes, err error)
	OrderInfo(ctx context.Context, req *v1.OrderInfoReq) (res *v1.OrderInfoRes, err error)
	OrderList(ctx context.Context, req *v1.OrderListReq) (res *v1.OrderListRes, err error)
	OrderPendingAcceptList(ctx context.Context, req *v1.OrderPendingAcceptListReq) (res *v1.OrderPendingAcceptListRes, err error)
	OrderPhotoInfo(ctx context.Context, req *v1.OrderPhotoInfoReq) (res *v1.OrderPhotoInfoRes, err error)
	OrderRealtimeInfo(ctx context.Context, req *v1.OrderRealtimeInfoReq) (res *v1.OrderRealtimeInfoRes, err error)
	OrderRecordingUpload(ctx context.Context, req *v1.OrderRecordingUploadReq) (res *v1.OrderRecordingUploadRes, err error)
	OrderWaiting(ctx context.Context, req *v1.OrderWaitingReq) (res *v1.OrderWaitingRes, err error)
	RegionLocation(ctx context.Context, req *v1.RegionLocationReq) (res *v1.RegionLocationRes, err error)
	RegionOption(ctx context.Context, req *v1.RegionOptionReq) (res *v1.RegionOptionRes, err error)
	Socket(ctx context.Context, req *v1.SocketReq) (res *v1.SocketRes, err error)
	StatisticsDailyInfo(ctx context.Context, req *v1.StatisticsDailyInfoReq) (res *v1.StatisticsDailyInfoRes, err error)
	WorkInfo(ctx context.Context, req *v1.WorkInfoReq) (res *v1.WorkInfoRes, err error)
}
