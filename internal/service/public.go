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
	IPublic interface {
		// NearbyDriver 附近司机
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		NearbyDriver(ctx context.Context, in *dto.PublicNearbyDriverIn) (out *dto.PublicNearbyDriverOut, err error)
	}
)

var (
	localPublic IPublic
)

func Public() IPublic {
	if localPublic == nil {
		panic("implement not found for interface IPublic, forgot register?")
	}
	return localPublic
}

func RegisterPublic(i IPublic) {
	localPublic = i
}
