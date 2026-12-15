package lua

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"saas-dd-business/internal/service/dto"
)

var trackSyncScript = redis.NewScript(`
	local timestamp = tonumber(ARGV[4])
	if timestamp > 0 then
		local prevTimestamp = tonumber(redis.call('HGET', KEYS[1], 'last_timestamp') or '0')
		if timestamp > prevTimestamp then
			local longitude = string.format('%.6f', tonumber(ARGV[2]))
			local latitude = string.format('%.6f', tonumber(ARGV[3]))
			redis.call('HSET', KEYS[1], 'mileage', ARGV[1], 'last_longitude', longitude, 'last_latitude', latitude, 'last_timestamp', ARGV[4])
		end
		redis.call('EXPIRE', KEYS[1], tonumber(ARGV[5]))
	end
	if #ARGV > 5 then
		return redis.call('ZREM', KEYS[2], unpack(ARGV, 6))
	end
	return 0
`)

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
func (l *Lua) TrackSync(ctx context.Context, in *dto.LuaTrackSyncIn) (out *dto.LuaTrackSyncOut, err error) {
	args := []any{0, 0, 0, 0, in.TTL.Seconds()}
	if in.Checkpoint != nil {
		args[0] = in.Checkpoint.Mileage
		args[1] = in.Checkpoint.Longitude
		args[2] = in.Checkpoint.Latitude
		args[3] = in.Checkpoint.Timestamp
	}
	if len(in.Raws) > 0 {
		args = append(args, gconv.SliceAny(in.Raws)...)
	}

	if err = trackSyncScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		in.Key + ":checkpoint",
		in.Key + ":points",
	}, args...).Err(); err != nil {
		return
	}

	return &dto.LuaTrackSyncOut{}, nil
}
