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
		//   - out.Status: 状态
		//   - err: 错误
		LocationReport(ctx context.Context, in *dto.LuaLocationReportIn) (out *dto.LuaLocationReportOut, err error)
		// TrackCheckpoint 轨迹检查点
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Key: 键
		//   - in.Mileage: 里程；单位：米
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//   - in.Timestamp: 时间戳；单位：毫秒
		//   - in.TTL: 有效期
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		TrackCheckpoint(ctx context.Context, in *dto.LuaTraceCheckpointIn) (out *dto.LuaTraceCheckpointOut, err error)
		// TrackMileage 轨迹里程
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Key: 键
		//   - in.StartAt: 开始时间
		//   - in.EndAt: 结束时间
		//
		// 返回:
		//   - out.Mileage: 里程；单位：米
		//   - out.Status: 状态
		//   - err: 错误
		TrackMileage(ctx context.Context, in *dto.LuaTrackMileageIn) (out *dto.LuaTrackMileageOut, err error)
		// TrackPoints 轨迹点
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Key: 键
		//   - in.Limit: 限制
		//
		// 返回:
		//   - out.Points: 轨迹点
		//   - err: 错误
		TrackPoints(ctx context.Context, in *dto.LuaTrackPointsIn) (out *dto.LuaTrackPointsOut, err error)
		// TrackRecovery 轨迹恢复
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Key: 键
		//   - in.GroupID: 分组编号
		//   - in.Mileage: 里程；单位：米
		//   - in.FirstAt: 起始时间
		//   - in.LastLongitude: 最后经度
		//   - in.LastLatitude: 最后纬度
		//   - in.LastAt: 最后时间
		//   - in.RecoveryAt: 恢复时间
		//   - in.TTL: 有效期
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		TrackRecovery(ctx context.Context, in *dto.LuaTrackRecoveryIn) (out *dto.LuaTrackRecoveryOut, err error)
		// TrackSave 轨迹保存
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Key: 键
		//   - in.GroupID: 分组编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//   - in.Timestamp: 时间戳；单位：毫秒
		//   - in.MaxGap: 最大间隙
		//   - in.MaxFuture: 最大未来时间偏差
		//   - in.MaxSpeed: 最大速度
		//   - in.TTL: 有效期
		//   - in.Finished: 是否已完成
		//
		// 返回:
		//   - out.Status: 状态；0=忽略，1=已处理，2=已完成，3=时间未同步，4=需要恢复
		//   - out.FinishedSnapshot: 已完成快照
		//   - out.RecoveryAt: 恢复时间
		//   - err: 错误
		TrackSave(ctx context.Context, in *dto.LuaTrackSaveIn) (out *dto.LuaTrackSaveOut, err error)
		// TrackSync 轨迹同步
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Key: 键
		//   - in.Raws: 原始数据
		//   - in.Checkpoint: 检查点
		//   - in.TTL: 有效期
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		TrackSync(ctx context.Context, in *dto.LuaTrackSyncIn) (out *dto.LuaTrackSyncOut, err error)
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
