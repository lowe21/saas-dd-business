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
	IRegion interface {
		// Fence 区域围栏
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.Polygon: 多边形
		//   - err: 错误
		Fence(ctx context.Context, in *dto.RegionFenceIn) (out *dto.RegionFenceOut, err error)
		// Location 区域定位
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - err: 错误
		Location(ctx context.Context, in *dto.RegionLocationIn) (out *dto.RegionLocationOut, err error)
	}
)

var (
	localRegion IRegion
)

func Region() IRegion {
	if localRegion == nil {
		panic("implement not found for interface IRegion, forgot register?")
	}
	return localRegion
}

func RegisterRegion(i IRegion) {
	localRegion = i
}
