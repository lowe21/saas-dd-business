package lua

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service/dto"
)

var locationReportScript = redis.NewScript(`
	local now = redis.call('TIME')
	local nowMilliseconds = tonumber(now[1]) * 1000 + math.floor(tonumber(now[2]) / 1000)
	local timestamp = tonumber(ARGV[3])
	if not timestamp or timestamp <= 0 or timestamp > nowMilliseconds + tonumber(ARGV[4]) then
		return -1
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
func (l *Lua) LocationReport(ctx context.Context, in *dto.LuaLocationReportIn) (out *dto.LuaLocationReportOut, err error) {
	value, err := locationReportScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		in.Key,
	}, in.Longitude, in.Latitude, in.Timestamp, in.MaxFuture.Milliseconds(), in.TTL.Seconds()).Int()
	if err != nil {
		return
	}
	if value < 0 {
		err = errcode.New(errcode.ErrValidationFailed, "时间戳无效或超出最大未来时间偏差")
		return
	}

	return &dto.LuaLocationReportOut{
		Status: value > 0,
	}, nil
}
