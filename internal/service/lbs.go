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
		// ParseCoords 位置服务解析坐标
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
		ParseCoords(ctx context.Context, in *dto.LBSParseCoordsIn) (out *dto.LBSParseCoordsOut, err error)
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
