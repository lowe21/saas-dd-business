package driver

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

var driverLocationReportScript = redis.NewScript(`
local timestamp = tonumber(ARGV[3])
local now = redis.call('TIME')
local nowMilliseconds = tonumber(now[1]) * 1000 + math.floor(tonumber(now[2]) / 1000)
if not timestamp or timestamp <= 0 or timestamp > nowMilliseconds + tonumber(ARGV[4]) then
    return 0
end
timestamp = math.min(timestamp, nowMilliseconds)

local prevTimestamp = tonumber(redis.call('HGET', KEYS[1], 'timestamp') or '0')
if timestamp <= prevTimestamp then
    return 0
end

redis.call('HSET', KEYS[1], 'longitude', ARGV[1], 'latitude', ARGV[2], 'timestamp', timestamp)
redis.call('EXPIRE', KEYS[1], tonumber(ARGV[5]))
return 1
`)

// LocationReport 司机位置上报
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//
// 返回:
//   - out: 无
//   - err: 错误
func (d *Driver) LocationReport(ctx context.Context, in *dto.DriverLocationReportIn) (out *dto.DriverLocationReportOut, err error) {
	driverWorkInfoOut, err := service.Driver().WorkInfo(ctx, &dto.DriverWorkInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverWorkInfoOut.OrderID != "" && driverWorkInfoOut.Status == constant.DriverWorkStatusDriving {
		if _, err = service.Order().Track(ctx, &dto.OrderTrackIn{
			OrderID:   driverWorkInfoOut.OrderID,
			DriverID:  in.DriverID,
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
			Timestamp: in.Timestamp,
		}); err != nil {
			return
		}
	}

	key := g.Server().GetName() + ":" + constant.DriverLocationKey + ":" + in.DriverID

	if err = driverLocationReportScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{key}, []any{
		in.Longitude,
		in.Latitude,
		in.Timestamp,
		constant.DriverLocationMaxFuture.Milliseconds(),
		int64(constant.DriverLocationTTL.Seconds()),
	}).Err(); err != nil {
		return
	}

	return &dto.DriverLocationReportOut{}, nil
}
