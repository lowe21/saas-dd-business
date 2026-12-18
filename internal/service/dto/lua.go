package dto

import (
	"time"

	"github.com/gogf/gf/v2/os/gtime"
)

type (
	LuaLocationInfoIn struct {
		Key string // 键
	}
	LuaLocationInfoOut struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	LuaLocationReportIn struct {
		Key       string        // 键
		DriverID  string        // 司机编号
		Longitude float64       // 经度
		Latitude  float64       // 纬度
		Timestamp int64         // 时间戳；单位：毫秒
		MaxFuture time.Duration // 最大未来时间偏差
		TTL       time.Duration // 有效期
	}
	LuaLocationReportOut struct {
		Status bool // 状态
	}
)

type (
	LuaTraceCheckpointIn struct {
		Key       string        // 键
		Mileage   float64       // 里程；单位：米
		Longitude float64       // 经度
		Latitude  float64       // 纬度
		Timestamp int64         // 时间戳；单位：毫秒
		TTL       time.Duration // 有效期
	}
	LuaTraceCheckpointOut struct{}
)

type (
	LuaTrackMileageIn struct {
		Key     string      // 键
		StartAt *gtime.Time // 开始时间
		EndAt   *gtime.Time // 结束时间
	}
	LuaTrackMileageOut struct {
		Mileage float64 // 里程；单位：米
		Status  bool    // 状态
	}
)

type (
	LuaTrackPointsIn struct {
		Key   string // 键
		Limit int    // 限制
	}
	LuaTrackPointsOut struct {
		Points []*LuaTrackPoint // 轨迹点
	}
	LuaTrackPoint struct {
		Raw       string  // 原始数据
		Mileage   float64 // 里程；单位：米
		Longitude float64 // 经度
		Latitude  float64 // 纬度
		Distance  float64 // 距离；单位：米
		Timestamp int64   // 时间戳；单位：毫秒
		Parsed    bool    // 是否已解析
	}
)

type (
	LuaTrackRecoveryIn struct {
		Key           string        // 键
		GroupID       string        // 分组编号
		Mileage       float64       // 里程；单位：米
		FirstAt       *gtime.Time   // 起始时间
		LastLongitude float64       // 最后经度
		LastLatitude  float64       // 最后纬度
		LastAt        *gtime.Time   // 最后时间
		RecoveryAt    *gtime.Time   // 恢复时间
		TTL           time.Duration // 有效期
	}
	LuaTrackRecoveryOut struct{}
)

type (
	LuaTrackSaveIn struct {
		Key       string        // 键
		GroupID   string        // 分组编号
		Longitude float64       // 经度
		Latitude  float64       // 纬度
		Timestamp int64         // 时间戳；单位：毫秒
		MaxGap    time.Duration // 最大间隙
		MaxFuture time.Duration // 最大未来时间偏差
		MaxSpeed  float64       // 最大速度
		TTL       time.Duration // 有效期
		Finished  bool          // 是否已完成
	}
	LuaTrackSaveOut struct {
		Status           int               // 状态；0=忽略，1=已处理，2=已完成，3=时间未同步，4=需要恢复
		FinishedSnapshot *LuaTrackSnapshot // 已完成快照
		RecoveryAt       *gtime.Time       // 恢复时间
	}
	LuaTrackSnapshot struct {
		Mileage   float64 // 里程；单位：米
		Longitude float64 // 经度
		Latitude  float64 // 纬度
		Timestamp int64   // 时间戳；单位：毫秒
	}
)

type (
	LuaTrackSyncIn struct {
		Key        string         // 键
		Raws       []string       // 原始数据
		Checkpoint *LuaTrackPoint // 检查点
		TTL        time.Duration  // 有效期
	}
	LuaTrackSyncOut struct{}
)
