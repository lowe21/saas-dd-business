// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"saas-dd-business/api/user/v1"
)

type IUserV1 interface {
	AccountInfo(ctx context.Context, req *v1.AccountInfoReq) (res *v1.AccountInfoRes, err error)
	AccountLogList(ctx context.Context, req *v1.AccountLogListReq) (res *v1.AccountLogListRes, err error)
	BasicInfo(ctx context.Context, req *v1.BasicInfoReq) (res *v1.BasicInfoRes, err error)
	FileURL(ctx context.Context, req *v1.FileURLReq) (res *v1.FileURLRes, err error)
	OrderBillingInfo(ctx context.Context, req *v1.OrderBillingInfoReq) (res *v1.OrderBillingInfoRes, err error)
	OrderCancel(ctx context.Context, req *v1.OrderCancelReq) (res *v1.OrderCancelRes, err error)
	OrderCancelInfo(ctx context.Context, req *v1.OrderCancelInfoReq) (res *v1.OrderCancelInfoRes, err error)
	OrderCreate(ctx context.Context, req *v1.OrderCreateReq) (res *v1.OrderCreateRes, err error)
	OrderCurrent(ctx context.Context, req *v1.OrderCurrentReq) (res *v1.OrderCurrentRes, err error)
	OrderInfo(ctx context.Context, req *v1.OrderInfoReq) (res *v1.OrderInfoRes, err error)
	OrderList(ctx context.Context, req *v1.OrderListReq) (res *v1.OrderListRes, err error)
	OrderPhotoInfo(ctx context.Context, req *v1.OrderPhotoInfoReq) (res *v1.OrderPhotoInfoRes, err error)
	OrderRealtimeInfo(ctx context.Context, req *v1.OrderRealtimeInfoReq) (res *v1.OrderRealtimeInfoRes, err error)
	OrderRecordingUpload(ctx context.Context, req *v1.OrderRecordingUploadReq) (res *v1.OrderRecordingUploadRes, err error)
	SettingChange(ctx context.Context, req *v1.SettingChangeReq) (res *v1.SettingChangeRes, err error)
	SettingInfo(ctx context.Context, req *v1.SettingInfoReq) (res *v1.SettingInfoRes, err error)
	Socket(ctx context.Context, req *v1.SocketReq) (res *v1.SocketRes, err error)
	UrgentContactAdd(ctx context.Context, req *v1.UrgentContactAddReq) (res *v1.UrgentContactAddRes, err error)
	UrgentContactDelete(ctx context.Context, req *v1.UrgentContactDeleteReq) (res *v1.UrgentContactDeleteRes, err error)
	UrgentContactList(ctx context.Context, req *v1.UrgentContactListReq) (res *v1.UrgentContactListRes, err error)
}
