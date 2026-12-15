package lua

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

var trackSaveScript = redis.NewScript(`
	local statusIgnored = 0
	local statusProcessed = 1
	local statusFinished = 2
	local statusTimeNotSynced = 3
	local statusNeedRecovery = 4
	local longitude = string.format('%.6f', tonumber(ARGV[2]))
	local latitude = string.format('%.6f', tonumber(ARGV[3]))
	local timestamp = tonumber(ARGV[4])
	local maxGap = tonumber(ARGV[5])
	local maxFuture = tonumber(ARGV[6])
	local maxSpeed = tonumber(ARGV[7])
	local ttl = tonumber(ARGV[8])
	local finish = ARGV[9] == '1'
	local now = redis.call('TIME')
	local nowMilliseconds = tonumber(now[1]) * 1000 + math.floor(tonumber(now[2]) / 1000)
	if not timestamp or timestamp <= 0 or timestamp > nowMilliseconds + maxFuture then
		return {statusIgnored}
	end
	timestamp = math.min(timestamp, nowMilliseconds)

	if redis.call('EXISTS', KEYS[1]) == 0 then
		return {statusNeedRecovery, nowMilliseconds}
	end
	local state = redis.call('HMGET', KEYS[1], 'group_id', 'mileage', 'timestamp', 'last_longitude', 'last_latitude', 'last_timestamp', 'finished')
	if state[1] ~= ARGV[1] then
		return {statusIgnored}
	end

	local function finishedSnapshot()
		local snapshot = redis.call('HMGET', KEYS[1], 'finished_longitude', 'finished_latitude', 'finished_timestamp')
		local snapshotTimestamp = tonumber(snapshot[3]) or timestamp
		if snapshotTimestamp > nowMilliseconds then
			return {statusTimeNotSynced}
		end
		return {statusFinished, state[2], snapshot[1], snapshot[2], snapshotTimestamp}
	end

	if state[7] == '1' then
		if not finish then
			return {statusIgnored}
		end
		return finishedSnapshot()
	end

	local prevTimestamp = tonumber(state[6] or '0')
	if finish then
		if prevTimestamp > nowMilliseconds then
			return {statusTimeNotSynced}
		end
		timestamp = math.max(timestamp, prevTimestamp)
	end

	local function saveCheckpoint(mileage, lastLongitude, lastLatitude, lastTimestamp)
		local currentTimestamp = tonumber(redis.call('HGET', KEYS[3], 'last_timestamp') or '0')
		lastTimestamp = tonumber(lastTimestamp or '0')
		if lastTimestamp > currentTimestamp then
			lastLongitude = string.format('%.6f', tonumber(lastLongitude))
			lastLatitude = string.format('%.6f', tonumber(lastLatitude))
			redis.call('HSET', KEYS[3], 'mileage', mileage, 'last_longitude', lastLongitude, 'last_latitude', lastLatitude, 'last_timestamp', lastTimestamp)
		end
		redis.call('EXPIRE', KEYS[3], ttl)
	end

	local function finishTrack()
		if not finish then
			return {statusProcessed}
		end
		local finishedMileage = redis.call('HGET', KEYS[1], 'mileage') or '0'
		local finishedLongitude = redis.call('HGET', KEYS[1], 'last_longitude') or longitude
		local finishedLatitude = redis.call('HGET', KEYS[1], 'last_latitude') or latitude
		local lastTimestamp = redis.call('HGET', KEYS[1], 'last_timestamp') or '0'
		saveCheckpoint(finishedMileage, finishedLongitude, finishedLatitude, lastTimestamp)
		redis.call('HSET', KEYS[1], 'finished', 1, 'finished_longitude', longitude, 'finished_latitude', latitude, 'finished_timestamp', timestamp)
		redis.call('EXPIRE', KEYS[1], ttl)
		redis.call('EXPIRE', KEYS[2], ttl)
		return {statusFinished, finishedMileage, longitude, latitude, timestamp}
	end

	if timestamp < tonumber(state[3]) or timestamp <= prevTimestamp then
		return finishTrack()
	end

	local distance = 0
	if prevTimestamp > 0 then
		local seconds = (timestamp - prevTimestamp) / 1000
		if seconds <= maxGap then
			local prevLongitude = tonumber(state[4])
			local prevLatitude = tonumber(state[5])
			local radians = math.pi / 180
			local sinLon = math.sin((longitude - prevLongitude) * radians / 2)
			local sinLat = math.sin((latitude - prevLatitude) * radians / 2)
			local a = math.cos(latitude * radians) * math.cos(prevLatitude * radians) * sinLon * sinLon + sinLat * sinLat
			distance = 12742000 * math.asin(math.sqrt(math.min(1, a)))
			if distance / seconds > maxSpeed then
				return finishTrack()
			end
		end
	end

	distance = tonumber(string.format('%.2f', distance))
	local mileage = string.format('%.2f', tonumber(state[2] or '0') + distance)
	redis.call('HSET', KEYS[1], 'mileage', mileage, 'last_longitude', longitude, 'last_latitude', latitude, 'last_timestamp', timestamp)
	redis.call('ZADD', KEYS[2], timestamp, cjson.encode({mileage = tonumber(mileage), distance = distance, longitude = tonumber(longitude), latitude = tonumber(latitude), timestamp = timestamp}))
	redis.call('EXPIRE', KEYS[1], ttl)
	redis.call('EXPIRE', KEYS[2], ttl)
	saveCheckpoint(mileage, longitude, latitude, timestamp)
	return finishTrack()
`)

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
func (l *Lua) TrackSave(ctx context.Context, in *dto.LuaTrackSaveIn) (out *dto.LuaTrackSaveOut, err error) {
	values, err := trackSaveScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		in.Key + ":state",
		in.Key + ":points",
		in.Key + ":checkpoint",
	}, in.GroupID, in.Longitude, in.Latitude, in.Timestamp, in.MaxGap.Seconds(), in.MaxFuture.Milliseconds(), in.MaxSpeed, in.TTL.Seconds(), in.Finished).Slice()
	if err != nil {
		return
	}

	status := gconv.Int(values[0])
	finishedSnapshot := (*dto.LuaTrackSnapshot)(nil)
	recoveryAt := gtime.New()

	switch status {
	case constant.TrackStatusIgnored:
	case constant.TrackStatusProcessed:
		if in.Finished {
			err = errcode.ErrOperationFailed
			return
		}
	case constant.TrackStatusFinished:
		if !in.Finished || len(values) != 5 || gconv.Int64(values[4]) <= 0 {
			err = errcode.ErrOperationFailed
			return
		}
		finishedSnapshot = &dto.LuaTrackSnapshot{
			Mileage:   gconv.Float64(values[1]),
			Longitude: gconv.Float64(values[2]),
			Latitude:  gconv.Float64(values[3]),
			Timestamp: gconv.Int64(values[4]),
		}
	case constant.TrackStatusTimeNotSynced:
		err = errcode.ErrOperationFailed
		return
	case constant.TrackStatusNeedRecovery:
		if len(values) != 2 || gconv.Int64(values[1]) <= 0 {
			err = errcode.ErrOperationFailed
			return
		}
		recoveryAt = gtime.NewFromTimeStamp(gconv.Int64(values[1]))
	default:
		err = errcode.ErrOperationFailed
		return
	}

	return &dto.LuaTrackSaveOut{
		Status:           status,
		FinishedSnapshot: finishedSnapshot,
		RecoveryAt:       recoveryAt,
	}, nil
}
