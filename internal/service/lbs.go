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
	ILBS interface {
		// DirectionCycling 位置服务骑行路线规划
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//
		// 返回:
		//   - out.Distance: 距离；单位：公里
		//   - out.Duration: 时长；单位：分钟
		//   - out.Steps: 路段
		//   - err: 错误
		DirectionCycling(ctx context.Context, in *dto.LBSDirectionCyclingIn) (out *dto.LBSDirectionCyclingOut, err error)
		// DirectionDriving 位置服务驾车路线规划
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//   - in.Policy: 策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//
		// 返回:
		//   - out.Distance: 距离；单位：公里
		//   - out.Duration: 时长；单位：分钟
		//   - out.Steps: 路段
		//   - err: 错误
		DirectionDriving(ctx context.Context, in *dto.LBSDirectionDrivingIn) (out *dto.LBSDirectionDrivingOut, err error)
		// ParseCoordinates 位置服务解析坐标
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//
		// 返回:
		//   - out.AdCode: 行政区划编码
		//   - out.Address: 地址
		//   - err: 错误
		ParseCoordinates(ctx context.Context, in *dto.LBSParseCoordinatesIn) (out *dto.LBSParseCoordinatesOut, err error)
	}
)

var (
	localLBS ILBS
)

func LBS() ILBS {
	if localLBS == nil {
		panic("implement not found for interface ILBS, forgot register?")
	}
	return localLBS
}

func RegisterLBS(i ILBS) {
	localLBS = i
}
