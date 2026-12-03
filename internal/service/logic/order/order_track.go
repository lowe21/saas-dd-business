package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"
	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

const orderTrackScript = `
local state = KEYS[1]
local points = KEYS[2]
local longitude = tonumber(ARGV[1])
local latitude = tonumber(ARGV[2])
local timestamp = tonumber(ARGV[3])
local maxGap = tonumber(ARGV[4])
local maxFuture = tonumber(ARGV[5])
local maxSpeed = tonumber(ARGV[6])
local ttl = tonumber(ARGV[7])
local now = redis.call('TIME')
local nowMilliseconds = tonumber(now[1]) * 1000 + math.floor(tonumber(now[2]) / 1000)
if not timestamp or timestamp <= 0 or timestamp > nowMilliseconds + maxFuture then
    return 0
end

if redis.call('EXISTS', state) == 0 then
    if not ARGV[9] then
        return -1
    end
    redis.call('HSET', state, 'driver_id', ARGV[8], 'driving_at', ARGV[9], 'driving_mileage', ARGV[10] or '0', 'last_longitude', ARGV[11] or '0', 'last_latitude', ARGV[12] or '0', 'last_timestamp', ARGV[13] or '0', 'finalized', 0)
    local tail = redis.call('ZREVRANGE', points, 0, 0)
    if #tail > 0 then
        local point = cjson.decode(tail[1])
        if point.driving_mileage and point.timestamp > tonumber(ARGV[13] or '0') then
            redis.call('HSET', state, 'driving_mileage', point.driving_mileage, 'last_longitude', point.longitude, 'last_latitude', point.latitude, 'last_timestamp', point.timestamp)
        end
    end
    redis.call('EXPIRE', state, ttl)
end
local values = redis.call('HMGET', state, 'driver_id', 'driving_at', 'driving_mileage', 'last_longitude', 'last_latitude', 'last_timestamp', 'finalized')
if values[1] ~= ARGV[8] then
    return 0
end
if values[7] == '1' then
    return 1
end
local drivingAt = tonumber(values[2])
local prevTimestamp = tonumber(values[6] or '0')
if timestamp < drivingAt or timestamp <= prevTimestamp then
    return 1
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
            return 1
        end
    end
end

local mileage = string.format('%.2f', tonumber(values[3] or '0') + distance)
local duration = math.max(0, math.floor((nowMilliseconds - drivingAt) / 1000))
redis.call('HSET', state, 'driving_mileage', mileage, 'driving_duration', duration, 'last_longitude', longitude, 'last_latitude', latitude, 'last_timestamp', timestamp)
redis.call('ZADD', points, timestamp, cjson.encode({driving_mileage = tonumber(mileage), distance = distance, longitude = longitude, latitude = latitude, timestamp = timestamp}))
redis.call('EXPIRE', state, ttl)
redis.call('EXPIRE', points, ttl)
return 1
`

// Track 订单轨迹
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//
// 返回:
// - out: 无
// - err: 错误
func (o *Order) Track(ctx context.Context, in *dto.OrderTrackIn) (out *dto.OrderTrackOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderTrackOut{}
		}
	}()

	stateKey := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}:state"
	pointsKey := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}:points"
	args := []any{
		in.Longitude, in.Latitude, in.Timestamp,
		constant.OrderTrackMaxGap.Seconds(), constant.OrderTrackMaxFuture.Milliseconds(), constant.OrderTrackMaxSpeed,
		int64(constant.OrderTrackTTL.Seconds()), in.DriverID,
	}

	result, err := g.Redis().Eval(ctx, orderTrackScript, 2, []string{stateKey, pointsKey}, args)
	if err != nil || result.Int() >= 0 {
		return
	}

	mutex := redsync.Mutex(constant.OrderTrackKey + ":sync:" + in.OrderID)
	if ctx, err = mutex.Lock(ctx); err != nil {
		return
	}
	defer func() {
		_ = mutex.Unlock(context.WithoutCancel(ctx))
	}()

	result, err = g.Redis().Eval(ctx, orderTrackScript, 2, []string{stateKey, pointsKey}, args)
	if err != nil || result.Int() >= 0 {
		return
	}

	orderEntity, err := model.FindOne[po.Order](ctx, dao.Order, model.WithUK(gdb.Map{
		dao.Order.OrderId: in.OrderID,
	}), model.WithCondition(gdb.Map{
		dao.Order.DriverId: in.DriverID,
		dao.Order.Status:   constant.OrderStatusDriving,
	}))
	if err != nil || orderEntity == nil {
		return
	}

	drivingMileage, err := model.Sum[po.OrderTrack](ctx, dao.OrderTrack, model.WithCondition(gdb.Map{
		dao.OrderTrack.OrderId:                   in.OrderID,
		model.WhereGTE(dao.OrderTrack.Timestamp): orderEntity.DrivingAt.TimestampMilli(),
	}), model.WithColumn(dao.OrderTrack.Distance))
	if err != nil {
		return
	}

	orderTrackEntities, err := model.FindAll[po.OrderTrack](ctx, dao.OrderTrack, model.WithFields(
		dao.OrderTrack.Longitude, dao.OrderTrack.Latitude, dao.OrderTrack.Timestamp,
	), model.WithCondition(gdb.Map{
		dao.OrderTrack.OrderId: in.OrderID,
	}), model.WithOrder(
		dao.OrderTrack.Timestamp, model.Desc,
	), model.WithLimit(1))
	if err != nil {
		return
	}

	args = append(args, orderEntity.DrivingAt.TimestampMilli(), drivingMileage)
	if len(orderTrackEntities) > 0 {
		args = append(args, orderTrackEntities[0].Longitude, orderTrackEntities[0].Latitude, orderTrackEntities[0].Timestamp)
	}

	result, err = g.Redis().Eval(ctx, orderTrackScript, 2, []string{stateKey, pointsKey}, args)
	if err != nil {
		return
	}
	if result.Int() < 0 {
		err = errcode.ErrOperationFailed
		return
	}

	return &dto.OrderTrackOut{}, nil
}
