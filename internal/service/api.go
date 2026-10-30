// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"saas-dd-business/internal/service/dto"
)

type (
	IAPI interface {
		// PublicNearbyDriver 附近司机
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out.DriverCount: 司机数量
		//   - out.EstimateFastest: 预计最快；单位：分钟
		//   - err: 错误
		PublicNearbyDriver(ctx context.Context, in *dto.APIPublicNearbyDriverIn) (out *dto.APIPublicNearbyDriverOut, err error)
	}
)

var (
	localAPI IAPI
)

func API() IAPI {
	if localAPI == nil {
		panic("implement not found for interface IAPI, forgot register?")
	}
	return localAPI
}

func RegisterAPI(i IAPI) {
	localAPI = i
}
