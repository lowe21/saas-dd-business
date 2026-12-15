package lua

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/service/dto"
)

var trackCheckpointScript = redis.NewScript(`
	local timestamp = tonumber(ARGV[4])
	local prevTimestamp = tonumber(redis.call('HGET', KEYS[1], 'last_timestamp') or '0')
	if timestamp > prevTimestamp then
		local longitude = string.format('%.6f', tonumber(ARGV[2]))
		local latitude = string.format('%.6f', tonumber(ARGV[3]))
		redis.call('HSET', KEYS[1], 'mileage', ARGV[1], 'last_longitude', longitude, 'last_latitude', latitude, 'last_timestamp', ARGV[4])
	end
	redis.call('EXPIRE', KEYS[1], tonumber(ARGV[5]))
	return 1
`)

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
func (l *Lua) TrackCheckpoint(ctx context.Context, in *dto.LuaTraceCheckpointIn) (out *dto.LuaTraceCheckpointOut, err error) {
	if err = trackCheckpointScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		in.Key + ":checkpoint",
	}, in.Mileage, in.Longitude, in.Latitude, in.Timestamp, in.TTL.Seconds()).Err(); err != nil {
		return
	}

	return &dto.LuaTraceCheckpointOut{}, nil
}
