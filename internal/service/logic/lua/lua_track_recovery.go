package lua

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/service/dto"
)

var trackRecoverScript = redis.NewScript(`
	if redis.call('EXISTS', KEYS[1]) == 1 then
		return 0
	end

	local mileage = ARGV[2] or '0'
	local lastLongitude = ARGV[4] or '0'
	local lastLatitude = ARGV[5] or '0'
	local lastTimestamp = tonumber(ARGV[6] or '0')
	local recoveryTimestamp = tonumber(ARGV[7])
	local checkpoint = redis.call('HMGET', KEYS[3], 'mileage', 'last_longitude', 'last_latitude', 'last_timestamp')
	local checkpointTimestamp = tonumber(checkpoint[4] or '0')
	if checkpointTimestamp > lastTimestamp and checkpointTimestamp <= recoveryTimestamp then
		mileage = checkpoint[1] or mileage
		lastLongitude = checkpoint[2] or lastLongitude
		lastLatitude = checkpoint[3] or lastLatitude
		lastTimestamp = checkpointTimestamp
	end

	local points = redis.call('ZREVRANGEBYSCORE', KEYS[2], recoveryTimestamp, '(' .. lastTimestamp, 'LIMIT', 0, 100)
	for _, item in ipairs(points) do
		local ok, point = pcall(cjson.decode, item)
		if ok and type(point) == 'table' then
			local pointMileage = tonumber(point.mileage)
			local pointLongitude = tonumber(point.longitude)
			local pointLatitude = tonumber(point.latitude)
			local pointTimestamp = tonumber(point.timestamp)
			if pointMileage and pointTimestamp and pointLongitude and pointLatitude and pointTimestamp > lastTimestamp and pointTimestamp <= recoveryTimestamp then
				mileage = pointMileage
				lastLongitude = pointLongitude
				lastLatitude = pointLatitude
				lastTimestamp = pointTimestamp
				break
			end
		end
	end

	lastLongitude = string.format('%.6f', tonumber(lastLongitude))
	lastLatitude = string.format('%.6f', tonumber(lastLatitude))
	redis.call('HSET', KEYS[1], 'group_id', ARGV[1], 'mileage', mileage, 'timestamp', ARGV[3], 'last_longitude', lastLongitude, 'last_latitude', lastLatitude, 'last_timestamp', lastTimestamp, 'finished', 0)
	redis.call('EXPIRE', KEYS[1], tonumber(ARGV[8]))
	if lastTimestamp > tonumber(redis.call('HGET', KEYS[3], 'last_timestamp') or '0') then
		redis.call('HSET', KEYS[3], 'mileage', mileage, 'last_longitude', lastLongitude, 'last_latitude', lastLatitude, 'last_timestamp', lastTimestamp)
	end
	redis.call('EXPIRE', KEYS[3], tonumber(ARGV[8]))
	return 1
`)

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
func (l *Lua) TrackRecovery(ctx context.Context, in *dto.LuaTrackRecoveryIn) (out *dto.LuaTrackRecoveryOut, err error) {
	if err = trackRecoverScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		in.Key + ":state",
		in.Key + ":points",
		in.Key + ":checkpoint",
	}, in.GroupID, in.Mileage, in.FirstAt.TimestampMilli(), in.LastLongitude, in.LastLatitude, in.LastAt.TimestampMilli(), in.RecoveryAt.TimestampMilli(), in.TTL.Seconds()).Err(); err != nil {
		return
	}

	return &dto.LuaTrackRecoveryOut{}, nil
}
