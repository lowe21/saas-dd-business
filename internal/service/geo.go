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
	IGeo interface {
		// RemoveIdleDriver 移除空闲司机
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		RemoveIdleDriver(ctx context.Context, in *dto.GeoRemoveIdleDriverIn) (out *dto.GeoRemoveIdleDriverOut, err error)
		// SearchIdleDriver 搜索空闲司机
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//   - in.Radius: 半径；单位：公里
		//
		// 返回:
		//   - out.List: 列表
		//   - err: 错误
		SearchIdleDriver(ctx context.Context, in *dto.GeoSearchIdleDriverIn) (out *dto.GeoSearchIdleDriverOut, err error)
		// SetIdleDriver 设置空闲司机
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.RegionID: 区域编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		SetIdleDriver(ctx context.Context, in *dto.GeoSetIdleDriverIn) (out *dto.GeoSetIdleDriverOut, err error)
	}
)

var (
	localGeo IGeo
)

func Geo() IGeo {
	if localGeo == nil {
		panic("implement not found for interface IGeo, forgot register?")
	}
	return localGeo
}

func RegisterGeo(i IGeo) {
	localGeo = i
}
