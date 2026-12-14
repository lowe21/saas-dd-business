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
	ILua interface {
		// LocationInfo 位置信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Key: 键
		//
		// 返回:
		//   - out.Longitude: 经度
		//   - out.Latitude: 纬度
		//   - err: 错误
		LocationInfo(ctx context.Context, in *dto.LuaLocationInfoIn) (out *dto.LuaLocationInfoOut, err error)
		// LocationReport 位置上报
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Key: 键
		//   - in.DriverID: 司机编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//   - in.Timestamp: 时间戳；单位：毫秒
		//   - in.MaxFuture: 最大未来时间偏差
		//   - in.TTL: 有效期
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		LocationReport(ctx context.Context, in *dto.LuaLocationReportIn) (out *dto.LuaLocationReportOut, err error)
	}
)

var (
	localLua ILua
)

func Lua() ILua {
	if localLua == nil {
		panic("implement not found for interface ILua, forgot register?")
	}
	return localLua
}

func RegisterLua(i ILua) {
	localLua = i
}
