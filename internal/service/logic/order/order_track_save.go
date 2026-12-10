package order

import (
	"context"

	"github.com/redis/go-redis/v9"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

var orderTrackScript = redis.NewScript(`
local statusIgnored = 0
local statusProcessed = 1
local statusFinalized = 2
local statusTimeNotSynced = 3
local statusNeedRecovery = 4
local longitude = tonumber(ARGV[1])
local latitude = tonumber(ARGV[2])
local timestamp = tonumber(ARGV[3])
local maxGap = tonumber(ARGV[4])
local maxFuture = tonumber(ARGV[5])
local maxSpeed = tonumber(ARGV[6])
local ttl = tonumber(ARGV[7])
local finish = ARGV[9] == '1'
local now = redis.call('TIME')
local nowMilliseconds = tonumber(now[1]) * 1000 + math.floor(tonumber(now[2]) / 1000)
if not timestamp or timestamp <= 0 or timestamp > nowMilliseconds + maxFuture then
    return {statusIgnored}
end
timestamp = math.min(timestamp, nowMilliseconds)

local function saveCheckpoint(drivingMileage, lastLongitude, lastLatitude, lastTimestamp)
    local currentTimestamp = tonumber(redis.call('HGET', KEYS[3], 'last_timestamp') or '0')
    lastTimestamp = tonumber(lastTimestamp or '0')
    if lastTimestamp > currentTimestamp then
        redis.call('HSET', KEYS[3], 'driving_mileage', drivingMileage, 'last_longitude', lastLongitude, 'last_latitude', lastLatitude, 'last_timestamp', lastTimestamp)
    end
    redis.call('EXPIRE', KEYS[3], ttl)
end

if redis.call('EXISTS', KEYS[1]) == 0 then
    return {statusNeedRecovery, timestamp}
end

local values = redis.call('HMGET', KEYS[1], 'driver_id', 'driving_timestamp', 'driving_mileage', 'last_longitude', 'last_latitude', 'last_timestamp', 'finalized')
if values[1] ~= ARGV[8] then
    return {statusIgnored}
end

local function finalizedSnapshot()
    local frozen = redis.call('HMGET', KEYS[1], 'finalized_timestamp', 'finalized_longitude', 'finalized_latitude')
    local finalizedTimestamp = tonumber(frozen[1]) or timestamp
    if finalizedTimestamp > nowMilliseconds then
        return {statusTimeNotSynced}
    end
    return {statusFinalized, values[3], finalizedTimestamp, frozen[2], frozen[3]}
end

if values[7] == '1' then
    if not finish then
        return {statusIgnored}
    end
    return finalizedSnapshot()
end

if finish and tonumber(values[6] or '0') > nowMilliseconds then
    return {statusTimeNotSynced}
end

local function finishTrack()
    if not finish then
        return {statusProcessed}
    end
    local finalizedMileage = redis.call('HGET', KEYS[1], 'driving_mileage') or '0'
    local finalizedLongitude = redis.call('HGET', KEYS[1], 'last_longitude') or ARGV[1]
    local finalizedLatitude = redis.call('HGET', KEYS[1], 'last_latitude') or ARGV[2]
    local lastTimestamp = redis.call('HGET', KEYS[1], 'last_timestamp') or '0'
    saveCheckpoint(finalizedMileage, finalizedLongitude, finalizedLatitude, lastTimestamp)
    redis.call('HSET', KEYS[1], 'finalized', 1, 'finalized_timestamp', timestamp, 'finalized_longitude', longitude, 'finalized_latitude', latitude)
    redis.call('EXPIRE', KEYS[1], ttl)
    redis.call('EXPIRE', KEYS[2], ttl)
    return {statusFinalized, finalizedMileage, timestamp, ARGV[1], ARGV[2]}
end

local drivingTimestamp = tonumber(values[2])
local prevTimestamp = tonumber(values[6] or '0')
if timestamp < drivingTimestamp or timestamp <= prevTimestamp then
    return finishTrack()
end

local distance = 0
if prevTimestamp > 0 then
    local seconds = (timestamp - prevTimestamp) / 1000
    if seconds <= maxGap then
        local prevLongitude = tonumber(values[4])
        local prevLatitude = tonumber(values[5])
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

local drivingMileage = string.format('%.2f', tonumber(values[3] or '0') + distance)
redis.call('HSET', KEYS[1], 'driving_mileage', drivingMileage, 'last_longitude', longitude, 'last_latitude', latitude, 'last_timestamp', timestamp)
redis.call('ZADD', KEYS[2], timestamp, cjson.encode({driving_mileage = tonumber(drivingMileage), distance = distance, longitude = longitude, latitude = latitude, timestamp = timestamp}))
redis.call('EXPIRE', KEYS[1], ttl)
redis.call('EXPIRE', KEYS[2], ttl)
saveCheckpoint(drivingMileage, longitude, latitude, timestamp)
return finishTrack()
`)

// TrackSave 保存订单轨迹
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//   - in.Finish: 是否结束轨迹；true=是，false=否
//
// 返回:
//   - out.Status: 状态
//   - out.RecoveryTimestamp: 恢复时间戳；单位：毫秒
//   - out.FinalizedSnapshot: 最终快照
//   - err: 错误
func (o *Order) TrackSave(ctx context.Context, in *dto.OrderTrackSaveIn) (out *dto.OrderTrackSaveOut, err error) {
	key := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}"

	values, err := orderTrackScript.Run(ctx, g.Redis().GetAdapter().Client().(redis.UniversalClient), []string{
		key + ":state",
		key + ":points",
		key + ":checkpoint",
	}, in.Longitude, in.Latitude, in.Timestamp, constant.OrderTrackMaxGap.Seconds(), constant.OrderTrackMaxFuture.Milliseconds(), constant.OrderTrackMaxSpeed, int64(constant.OrderTrackTTL.Seconds()), in.DriverID, in.Finish).Slice()
	if err != nil {
		return
	}
	if len(values) == 0 {
		err = errcode.New(errcode.ErrOperationFailed, "保存订单轨迹失败")
		return
	}

	status := gconv.Int(values[0])
	recoveryTimestamp := int64(0)
	finalizedSnapshot := (*dto.OrderTrackSnapshot)(nil)

	switch status {
	case constant.OrderTrackStatusIgnored:
	case constant.OrderTrackStatusProcessed:
		if in.Finish {
			err = errcode.ErrOperationFailed
			return
		}
	case constant.OrderTrackStatusFinalized:
		if !in.Finish || len(values) != 5 || gconv.Int64(values[2]) <= 0 {
			err = errcode.ErrOperationFailed
			return
		}
		finalizedSnapshot = &dto.OrderTrackSnapshot{
			DrivingMileage: gconv.Float64(values[1]),
			Longitude:      gconv.Float64(values[3]),
			Latitude:       gconv.Float64(values[4]),
			Timestamp:      gconv.Int64(values[2]),
		}
	case constant.OrderTrackStatusNeedRecovery:
		if len(values) != 2 || gconv.Int64(values[1]) <= 0 {
			err = errcode.ErrOperationFailed
			return
		}
		recoveryTimestamp = gconv.Int64(values[1])
	case constant.OrderTrackStatusTimeNotSynced:
		err = errcode.New(errcode.ErrOperationFailed, "订单轨迹时间未同步，请稍后再试")
		return
	default:
		err = errcode.ErrOperationFailed
		return
	}

	return &dto.OrderTrackSaveOut{
		Status:            status,
		RecoveryTimestamp: recoveryTimestamp,
		FinalizedSnapshot: finalizedSnapshot,
	}, nil
}
